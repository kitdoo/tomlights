<script setup>
// The order inquiry as an email to the shop: a greeting from the team, then
// an email the visitor writes — To: the shop's address, From: their email,
// name and phone, the products picked from the catalog (the "+" on a card or
// "Dodaj proizvode" here) with free-text quantities, and the project.
// POST /api/inquiry emails it to the shop with Reply-To set to the visitor.
// Validated with the schema the server uses (shared/utils/inquirySchema.js).
import { contacts, telHref } from '~/config/site.js'

const { t } = useI18n()
const { rows, removeRow, reset, scrollToForm } = useInquiry()

const schema = computed(() => inquirySchema((key) => t(`inquiry.errors.${key}`)))
const form = reactive({ email: '', phone: '', name: '', items: rows, message: '' })
const website = ref('') // honeypot
const sending = ref(false)
const sent = ref(false)
const error = ref('')

const anchor = INQUIRY_ANCHOR
const canAdd = computed(() => rows.value.length < INQUIRY_MAX_ITEMS)

// After the picker: focus the first added row's quantity.
function onPicked(added) {
  if (added.length) scrollToForm(added[0])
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
  <div :id="anchor" class="mx-auto max-w-2xl scroll-mt-20">
    <!-- The team's greeting -->
    <div class="flex items-end gap-3">
      <span class="flex size-11 shrink-0 items-center justify-center rounded-full bg-ink text-xs font-bold tracking-wide text-white" aria-hidden="true">TOM</span>
      <div class="rounded-2xl rounded-bl-sm bg-subtle px-5 py-4">
        <p class="font-semibold">{{ t('inquiry.greeting') }}</p>
        <p class="mt-1 leading-relaxed text-muted">{{ t('inquiry.greetingText', { email: contacts.email }) }}</p>
      </div>
    </div>

    <!-- Sent: the team's answer -->
    <div v-if="sent" class="mt-4 flex items-end gap-3" role="status">
      <span class="size-11 shrink-0" aria-hidden="true" />
      <div class="rounded-2xl rounded-bl-sm bg-butter-300 px-5 py-4">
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
      class="relative mt-4 overflow-hidden rounded-2xl rounded-br-sm border border-line bg-white shadow-sm sm:ml-14"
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

      <div class="p-5 sm:p-6">
        <div class="grid gap-4 sm:grid-cols-3">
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

        <fieldset class="mt-6">
          <legend class="text-sm font-medium text-ink">{{ t('inquiry.products') }} <span class="text-red-600" aria-hidden="true">*</span></legend>
          <p class="mt-1 text-sm text-muted">{{ t('inquiry.productsHint') }}</p>
          <ul v-if="rows.length" class="mt-3 divide-y divide-line border-y border-line">
            <li v-for="(row, i) in rows" :key="row.id" class="flex flex-wrap items-start gap-3 py-3 sm:flex-nowrap">
              <img :src="row.product?.image" alt="" class="size-16 shrink-0 rounded-md bg-subtle object-cover" loading="lazy">
              <div class="min-w-0 flex-1">
                <p class="text-sm font-semibold leading-snug">{{ row.product?.name || row.sku }}</p>
                <p class="truncate font-mono text-xs text-muted">{{ row.sku }}</p>
                <PriceTag v-if="row.product" :item="row.product" class="mt-1" />
              </div>
              <UFormField :name="`items.${i}.quantity`" class="w-full sm:w-40 sm:shrink-0">
                <UInput
                  v-model="row.quantity"
                  class="w-full"
                  :placeholder="t('inquiry.quantityPlaceholder')"
                  :aria-label="t('inquiry.quantityLabel', { n: i + 1 })"
                  :data-qty-row="row.id"
                  autocomplete="off"
                  maxlength="40"
                />
              </UFormField>
              <UButton
                color="neutral"
                variant="ghost"
                icon="i-lucide-x"
                class="shrink-0"
                :aria-label="t('inquiry.removeRow', { n: i + 1 })"
                @click="removeRow(row.id)"
              />
            </li>
          </ul>
          <UFormField name="items" class="mt-1" />
          <InquiryPicker v-if="canAdd" class="mt-3" @added="onPicked" />
        </fieldset>

        <UFormField name="message" :label="t('inquiry.message')" class="mt-6">
          <UTextarea v-model="form.message" class="w-full" :rows="4" maxlength="4000" :placeholder="t('inquiry.messagePlaceholder')" />
        </UFormField>

        <p v-if="error" class="mt-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ error }}</p>

        <div class="mt-6 flex flex-wrap items-center justify-between gap-4">
          <p class="text-sm text-muted">
            {{ t('inquiry.orCall') }} <a :href="telHref" class="font-medium text-ink underline underline-offset-2">{{ contacts.phone }}</a>
          </p>
          <UButton type="submit" color="neutral" size="lg" :loading="sending" trailing-icon="i-lucide-send">{{ t('inquiry.send') }}</UButton>
        </div>
        <p class="mt-3 text-xs text-muted">
          {{ t('inquiry.privacy') }}
          <NuxtLink to="/politika-privatnosti" class="underline underline-offset-2 hover:text-ink">{{ t('inquiry.privacyLink') }}</NuxtLink>
        </p>
      </div>
    </UForm>
  </div>
</template>
