<script setup>
// The order inquiry as an email the visitor writes to the shop — To: the
// shop's address, From: their email, name and phone, the products picked from the catalog (the "+" on a card or
// "Dodaj proizvode" here) with free-text quantities, and the project.
// POST /api/inquiry emails it to the shop with Reply-To set to the visitor.
// Validated with the schema the server uses (shared/utils/inquirySchema.js).
import { contacts } from '~/config/site.js'

const { t } = useI18n()
const { rows, removeRow, reset, focusRow } = useInquiry()

const schema = computed(() => inquirySchema((key) => t(`inquiry.errors.${key}`)))
const form = reactive({ email: '', phone: '', name: '', items: rows, message: '' })
const website = ref('') // honeypot
const sending = ref(false)
const sent = ref(false)
const error = ref('')

const anchor = INQUIRY_ANCHOR
const canAdd = computed(() => rows.value.length < INQUIRY_MAX_ITEMS)
const maxQuantity = INQUIRY_MAX_QUANTITY

// After the picker: focus the first added row's quantity.
function onPicked(added) {
  if (added.length) nextTick(() => focusRow(added[0]))
}

const ERRORS = {
  RESOURCE_EXHAUSTED: 'inquiry.errors.rateLimited',
  UNAVAILABLE: 'inquiry.errors.unavailable',
  INVALID_ARGUMENT: 'inquiry.errors.invalid',
}
async function send(event) {
  error.value = ''
  sending.value = true
  try {
    await $fetch('/api/inquiry', { method: 'POST', body: { ...event.data, website: website.value } })
    sent.value = true
    reset()
    form.message = ''
  } catch (err) {
    const code = err?.data?.data?.error?.code || err?.data?.error?.code
    error.value = t(ERRORS[code] || 'inquiry.errors.generic', { email: contacts.email })
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <div :id="anchor">
    <!-- Sent: the team's answer -->
    <div v-if="sent" role="status">
      <div class="rounded-2xl bg-butter-300 px-5 py-4">
        <p class="font-semibold">{{ t('inquiry.sentLead') }}</p>
        <p class="mt-1 leading-relaxed">{{ t('inquiry.sentText') }}</p>
        <button type="button" class="mt-3 text-sm font-medium underline underline-offset-2" @click="sent = false">{{ t('inquiry.sendAnother') }}</button>
      </div>
    </div>

    <!-- The visitor's email -->
    <UForm
      v-else
      :schema="schema"
      :state="form"
      class="relative overflow-hidden rounded-2xl border border-line bg-white shadow-sm"
      @submit="send"
    >
      <div class="absolute left-0 top-0 size-0 overflow-hidden" aria-hidden="true">
        <label>Website <input v-model="website" type="text" tabindex="-1" autocomplete="off"></label>
      </div>

      <!-- Email header: who it goes to -->
      <div class="flex items-center gap-3 border-b border-line bg-subtle px-5 py-3 sm:px-6">
        <UIcon name="i-lucide-mail" class="size-5 shrink-0 text-muted" />
        <p class="min-w-0 text-sm">
          <span class="font-semibold">{{ t('inquiry.mailTitle') }}</span>
          <span class="text-muted"> · {{ t('inquiry.mailTo') }}</span>
          <a :href="`mailto:${contacts.email}`" class="font-medium">{{ contacts.email }}</a>
        </p>
      </div>

      <div class="p-4 sm:p-5">
        <div class="grid gap-3 sm:grid-cols-3">
          <UFormField name="email" :label="t('inquiry.email')" :hint="t('inquiry.emailHint')" required class="sm:col-span-3">
            <UInput v-model="form.email" type="email" class="w-full" autocomplete="email" maxlength="254" icon="i-lucide-at-sign" />
          </UFormField>
          <UFormField name="name" :label="t('inquiry.name')" required class="sm:col-span-2">
            <UInput v-model="form.name" class="w-full" autocomplete="name" maxlength="200" />
          </UFormField>
          <UFormField name="phone" :label="t('inquiry.phone')" required>
            <UInput v-model="form.phone" type="tel" class="w-full" autocomplete="tel" maxlength="40" />
          </UFormField>
        </div>

        <fieldset class="mt-4">
          <legend class="text-sm font-medium text-ink">{{ t('inquiry.products') }} <span class="text-red-600" aria-hidden="true">*</span></legend>
          <ul v-if="rows.length" class="mt-3 divide-y divide-line border-y border-line">
            <li v-for="(row, i) in rows" :key="row.id" class="flex flex-wrap items-start gap-3 py-2 sm:flex-nowrap">
              <img :src="imageSrc(row.product?.image, 160)" alt="" class="size-16 shrink-0 rounded-md bg-subtle object-cover" loading="lazy">
              <div class="min-w-0 flex-1">
                <p class="text-sm font-semibold leading-snug">{{ row.product?.name || row.sku }}</p>
                <!-- SKUs are long with no spaces: allow a break after each "_". -->
                <p class="font-mono text-xs text-muted [overflow-wrap:anywhere]">
                  <template v-for="(part, k) in row.sku.split('_')" :key="k">{{ k ? '_' : '' }}<wbr v-if="k">{{ part }}</template>
                </p>
                <PriceTag v-if="row.product" :item="row.product" class="mt-1" />
              </div>
              <!-- Quantity and remove share a line, also on phones. -->
              <div class="flex w-full items-start gap-2 sm:w-auto sm:shrink-0">
                <UFormField :name="`items.${i}.quantity`" class="min-w-0 flex-1 sm:w-40 sm:flex-none">
                  <div class="flex items-center gap-2">
                    <UInputNumber
                      v-model="row.quantity"
                      class="w-full"
                      :min="1"
                      :max="maxQuantity"
                      :step="1"
                      color="neutral"
                      :increment="{ color: 'neutral', variant: 'link' }"
                      :decrement="{ color: 'neutral', variant: 'link' }"
                      :aria-label="t('inquiry.quantityLabel', { n: i + 1 })"
                      :data-qty-row="row.id"
                    />
                    <span class="shrink-0 text-sm text-muted">{{ t('inquiry.pieces') }}</span>
                  </div>
                </UFormField>
                <UButton
                  color="neutral"
                  variant="ghost"
                  icon="i-lucide-x"
                  class="shrink-0"
                  :aria-label="t('inquiry.removeRow', { n: i + 1 })"
                  @click="removeRow(row.id)"
                />
              </div>
            </li>
          </ul>
          <UFormField name="items" class="mt-1" />
          <InquiryPicker v-if="canAdd" class="mt-3" @added="onPicked" />
        </fieldset>

        <UFormField name="message" :label="t('inquiry.message')" class="mt-4">
          <UTextarea v-model="form.message" class="w-full" :rows="7" maxlength="4000" :placeholder="t('inquiry.messagePlaceholder')" />
        </UFormField>

        <p v-if="error" class="mt-3 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ error }}</p>

        <p class="mt-3 text-xs text-muted">
          {{ t('inquiry.privacy') }}
          <NuxtLink to="/politika-privatnosti" class="underline underline-offset-2 hover:text-ink">{{ t('inquiry.privacyLink') }}</NuxtLink>
        </p>
        <div class="mt-3 flex justify-end">
          <UButton type="submit" color="neutral" size="lg" :loading="sending" trailing-icon="i-lucide-send">{{ t('inquiry.send') }}</UButton>
        </div>
      </div>
    </UForm>
  </div>
</template>
