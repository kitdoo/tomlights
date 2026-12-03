<script setup>
const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
const props = defineProps({
  product: { type: Object, required: true },
})

const records = ref([])
const loading = ref(false)
const now = ref(Math.floor(Date.now() / 1000))

async function load() {
  loading.value = true
  try {
    const res = await api(`/api/admin/products/${props.product.id}/prices`)
    records.value = res.items
    now.value = Math.floor(Date.now() / 1000)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    loading.value = false
  }
}
onMounted(load)

// Mirrors the backend: the discount in effect wins, else the newest started
// regular price. records are ordered by startsAt descending.
const started = computed(() => records.value.filter((r) => Number(r.startsAt) <= now.value))
const currentRegular = computed(() => started.value.find((r) => r.kind === 'PRICE_KIND_REGULAR'))
const currentDiscount = computed(() => started.value.find((r) => r.kind === 'PRICE_KIND_DISCOUNT' && (!r.endsAt || Number(r.endsAt) > now.value)))

function state(r) {
  if (Number(r.startsAt) > now.value) return 'scheduled'
  if (r.id === currentDiscount.value?.id || r.id === currentRegular.value?.id) return 'active'
  return 'past'
}
const STATE_COLOR = { active: 'success', scheduled: 'info', past: 'neutral' }

const regular = reactive({ amount: '', startsAt: '' })
const discount = reactive({ mode: 'percent', percent: '', amount: '', startsAt: '', endsAt: '' })
const saving = ref('')
const modeItems = computed(() => [
  { value: 'percent', label: t('admin.prices.byPercent') },
  { value: 'final', label: t('admin.prices.byFinal') },
])

async function create(kind) {
  const body = { kind }
  if (kind === 'PRICE_KIND_REGULAR') {
    body.priceAmount = parseAmount(regular.amount)
    body.startsAt = fromDateTimeInput(regular.startsAt)
    if (!body.priceAmount) return toast.add({ title: t('admin.prices.amount'), color: 'warning' })
  } else {
    if (discount.mode === 'percent') {
      body.discountPercentage = Number(discount.percent)
      if (!(body.discountPercentage >= 1 && body.discountPercentage <= 99)) return toast.add({ title: t('admin.prices.percent'), color: 'warning' })
    } else {
      body.priceAmount = parseAmount(discount.amount)
      if (!body.priceAmount) return toast.add({ title: t('admin.prices.finalPrice'), color: 'warning' })
    }
    body.startsAt = fromDateTimeInput(discount.startsAt)
    body.endsAt = fromDateTimeInput(discount.endsAt)
  }
  saving.value = kind
  try {
    await api(`/api/admin/products/${props.product.id}/prices`, { method: 'POST', body })
    toast.add({ title: t('admin.common.saved'), color: 'success' })
    Object.assign(regular, { amount: '', startsAt: '' })
    Object.assign(discount, { percent: '', amount: '', startsAt: '', endsAt: '' })
    await load()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = ''
  }
}

async function cancel(r) {
  if (!window.confirm(t('admin.prices.cancelConfirm'))) return
  try {
    await api(`/api/admin/products/${props.product.id}/prices/${r.id}`, { method: 'DELETE', query: { etag: r.etag } })
    await load()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
</script>

<template>
  <div class="space-y-4">
    <section class="rounded-lg border border-line bg-white p-4">
      <h2 class="font-semibold">{{ t('admin.prices.current') }}</h2>
      <p v-if="product.priceOnRequest" class="mt-2 text-muted">{{ t('katalog.priceOnRequest') }}</p>
      <div class="mt-3 flex flex-wrap items-baseline gap-3">
        <template v-if="currentDiscount">
          <span class="text-2xl font-bold">{{ formatMoney(currentDiscount.priceAmount) }}</span>
          <s v-if="currentRegular" class="text-muted">{{ formatMoney(currentRegular.priceAmount) }}</s>
          <UBadge color="primary" class="text-ink">−{{ currentDiscount.discountPercentage }}%</UBadge>
        </template>
        <span v-else-if="currentRegular" class="text-2xl font-bold">{{ formatMoney(currentRegular.priceAmount) }}</span>
        <span v-else class="text-muted">{{ t('admin.prices.noPrice') }}</span>
      </div>
    </section>

    <div class="grid gap-4 lg:grid-cols-2">
      <form class="space-y-4 rounded-lg border border-line bg-white p-4" @submit.prevent="create('PRICE_KIND_REGULAR')">
        <h2 class="font-semibold">{{ t('admin.prices.addRegular') }}</h2>
        <UFormField :label="t('admin.prices.amount')" required>
          <UInput v-model="regular.amount" inputmode="decimal" placeholder="12.990,00" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.prices.startsAt')" :hint="t('admin.prices.startsNow')">
          <UInput v-model="regular.startsAt" type="datetime-local" class="w-full" />
        </UFormField>
        <div class="flex justify-end">
          <UButton type="submit" color="primary" :loading="saving === 'PRICE_KIND_REGULAR'" icon="i-lucide-plus">{{ t('admin.common.add') }}</UButton>
        </div>
      </form>

      <form class="space-y-4 rounded-lg border border-line bg-white p-4" @submit.prevent="create('PRICE_KIND_DISCOUNT')">
        <h2 class="font-semibold">{{ t('admin.prices.addDiscount') }}</h2>
        <UFormField :label="t('admin.prices.discountBy')">
          <URadioGroup v-model="discount.mode" :items="modeItems" orientation="horizontal" />
        </UFormField>
        <UFormField v-if="discount.mode === 'percent'" :label="t('admin.prices.percent')" required>
          <UInput v-model="discount.percent" type="number" min="1" max="99" class="w-full" />
        </UFormField>
        <UFormField v-else :label="t('admin.prices.finalPrice')" required>
          <UInput v-model="discount.amount" inputmode="decimal" class="w-full" />
        </UFormField>
        <div class="grid gap-4 sm:grid-cols-2">
          <UFormField :label="t('admin.prices.startsAt')" :hint="t('admin.prices.startsNow')">
            <UInput v-model="discount.startsAt" type="datetime-local" class="w-full" />
          </UFormField>
          <UFormField :label="t('admin.prices.endsAt')" :hint="t('admin.prices.endsAtHint')">
            <UInput v-model="discount.endsAt" type="datetime-local" class="w-full" />
          </UFormField>
        </div>
        <div class="flex justify-end">
          <UButton type="submit" color="primary" :loading="saving === 'PRICE_KIND_DISCOUNT'" icon="i-lucide-plus">{{ t('admin.common.add') }}</UButton>
        </div>
      </form>
    </div>

    <section class="rounded-lg border border-line bg-white">
      <h2 class="border-b border-line p-5 font-semibold">{{ t('admin.prices.history') }}</h2>
      <div class="overflow-x-auto">
        <table class="w-full min-w-[720px] text-left text-sm">
          <thead class="bg-subtle text-xs uppercase tracking-wide text-muted">
            <tr>
              <th class="px-4 py-3">{{ t('admin.prices.type') }}</th>
              <th class="px-4 py-3 text-right">{{ t('admin.prices.price') }}</th>
              <th class="px-4 py-3 text-right">{{ t('admin.prices.percent') }}</th>
              <th class="px-4 py-3">{{ t('admin.prices.startsAt') }}</th>
              <th class="px-4 py-3">{{ t('admin.prices.endsAt') }}</th>
              <th class="px-4 py-3">{{ t('admin.prices.createdAt') }}</th>
              <th class="px-4 py-3" />
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in records" :key="r.id" class="border-t border-line">
              <td class="px-4 py-3">
                {{ r.kind === 'PRICE_KIND_DISCOUNT' ? t('admin.prices.discount') : t('admin.prices.regular') }}
                <UBadge :color="STATE_COLOR[state(r)]" variant="subtle" size="sm" class="ml-2">{{ t(`admin.prices.${state(r)}`) }}</UBadge>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap">{{ formatMoney(r.priceAmount) }}</td>
              <td class="px-4 py-3 text-right">{{ r.kind === 'PRICE_KIND_DISCOUNT' ? `${r.discountPercentage}%` : '' }}</td>
              <td class="px-4 py-3 whitespace-nowrap">{{ formatDateTime(r.startsAt) }}</td>
              <td class="px-4 py-3 whitespace-nowrap">{{ r.kind === 'PRICE_KIND_DISCOUNT' ? (formatDateTime(r.endsAt) || '—') : '' }}</td>
              <td class="px-4 py-3 whitespace-nowrap text-muted">{{ formatDateTime(r.createdAt) }}</td>
              <td class="px-4 py-3 text-right">
                <UButton v-if="state(r) === 'scheduled'" size="xs" color="error" variant="ghost" icon="i-lucide-x" @click="cancel(r)">{{ t('admin.prices.cancel') }}</UButton>
              </td>
            </tr>
            <tr v-if="!loading && !records.length">
              <td colspan="7" class="px-4 py-8 text-center text-muted">{{ t('admin.common.empty') }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
