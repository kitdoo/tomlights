<script setup>
import { ORDER_STATUSES } from '~/config/catalog.js'

definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const toast = useToast()
const { api, download } = useAdminApi()
const errorMessage = useErrorMessage()
useHead({ title: () => `${t('admin.orders.title')} | ${t('admin.title')}` })

// Select items cannot use '' as a value, hence the 'all' sentinel.
const ALL = 'all'
// The period defaults to the current month (usePeriod.js).
const filters = reactive({ period: defaultPeriod(), status: ALL, q: '' })
const items = ref([])
const total = ref(0)
const sum = ref('0')
const nextCursor = ref('')
const loading = ref(false)

const statusOptions = computed(() => [
  { value: ALL, label: t('admin.common.all') },
  ...ORDER_STATUSES.map((s) => ({ value: s, label: t(`admin.orders.statuses.${s}`) })),
])
const otherFilters = computed(() => ({
  status: filters.status === ALL ? undefined : filters.status,
  q: filters.q.trim() || undefined,
}))
const query = computed(() => ({ ...periodQuery(filters.period), ...otherFilters.value }))

// Excel export: its own period, starting from the list's when opened; the
// status and search filters of the list apply too.
const exportOpen = ref(false)
const exportPeriod = ref(defaultPeriod())
watch(exportOpen, (open) => {
  if (open) exportPeriod.value = { ...filters.period }
})
const exporting = ref(false)
async function exportXlsx() {
  exporting.value = true
  try {
    await download('/api/admin/orders.xlsx', {
      ...periodQuery(exportPeriod.value),
      ...otherFilters.value,
      name: periodDays(exportPeriod.value).label,
    })
    exportOpen.value = false
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    exporting.value = false
  }
}

async function load({ reset = true } = {}) {
  loading.value = true
  try {
    const res = await api('/api/admin/orders', { query: { ...query.value, cursor: reset ? undefined : nextCursor.value } })
    items.value = reset ? res.items : [...items.value, ...res.items]
    total.value = res.total
    sum.value = res.sumTotalAmount
    nextCursor.value = res.nextCursor
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    loading.value = false
  }
}

let timer
watch(() => filters.q, () => {
  clearTimeout(timer)
  timer = setTimeout(() => load(), 300)
})
watch(() => [filters.period, filters.status], () => load(), { deep: true })
onMounted(() => load())

function reset() {
  Object.assign(filters, { period: defaultPeriod(), status: ALL, q: '' })
}
const itemCount = (o) => (o.items || []).reduce((n, it) => n + Number(it.quantity || 0), 0)

// The whole row opens the order (the number stays a real link for the
// keyboard). Ctrl/Cmd-click opens a new tab; selecting text does not open.
function openOrder(o, event) {
  if (window.getSelection()?.toString()) return
  const path = `/admin/orders/${o.id}`
  if (event.metaKey || event.ctrlKey) window.open(path, '_blank')
  else navigateTo(path)
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold">{{ t('admin.orders.title') }} <span class="text-base font-normal text-muted">({{ total }})</span></h1>
      <div class="flex gap-2">
        <UPopover v-model:open="exportOpen">
          <UButton color="neutral" variant="outline" icon="i-lucide-download" :loading="exporting">{{ t('admin.orders.export') }}</UButton>
          <template #content>
            <div class="w-[22rem] max-w-[90vw] space-y-4 p-4">
              <p class="font-semibold">{{ t('admin.orders.exportTitle') }}</p>
              <PeriodPicker v-model="exportPeriod" />
              <p class="text-xs text-muted">{{ t('admin.orders.exportHint') }}</p>
              <div class="flex justify-end">
                <UButton color="primary" icon="i-lucide-download" :loading="exporting" @click="exportXlsx">{{ t('admin.orders.download') }}</UButton>
              </div>
            </div>
          </template>
        </UPopover>
        <UButton to="/admin/orders/new" color="primary" icon="i-lucide-plus">{{ t('admin.orders.new') }}</UButton>
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-end gap-3">
      <PeriodPicker v-model="filters.period" />
      <UFormField :label="t('admin.orders.status')"><USelect v-model="filters.status" :items="statusOptions" class="w-40" /></UFormField>
      <UFormField :label="t('admin.common.search')" class="min-w-64 flex-1">
        <div class="flex gap-2">
          <UInput v-model="filters.q" icon="i-lucide-search" :placeholder="t('admin.orders.searchPlaceholder')" class="w-full" />
          <UButton color="neutral" variant="ghost" icon="i-lucide-rotate-ccw" :aria-label="t('admin.common.reset')" @click="reset" />
        </div>
      </UFormField>
    </div>

    <div class="mt-4 overflow-x-auto rounded-lg border border-line bg-white">
      <table class="w-full min-w-[760px] text-left text-sm">
        <thead class="border-b border-line bg-subtle text-xs uppercase tracking-wide text-muted">
          <tr>
            <th class="px-4 py-3">{{ t('admin.orders.date') }}</th>
            <th class="px-4 py-3">{{ t('admin.orders.number') }}</th>
            <th class="px-4 py-3">{{ t('admin.orders.status') }}</th>
            <th class="px-4 py-3">{{ t('admin.orders.customer') }}</th>
            <th class="px-4 py-3 text-right">{{ t('admin.orders.itemCount') }}</th>
            <th class="px-4 py-3 text-right">{{ t('admin.orders.total') }}</th>
            <th class="px-4 py-3">{{ t('admin.orders.note') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in items" :key="o.id" class="cursor-pointer border-b border-line last:border-0 hover:bg-subtle" @click="openOrder(o, $event)">
            <td class="px-4 py-3 whitespace-nowrap">{{ formatDate(o.orderedAt) }}</td>
            <td class="px-4 py-3"><NuxtLink :to="`/admin/orders/${o.id}`" class="font-medium hover:underline" @click.stop>{{ o.number }}</NuxtLink></td>
            <td class="px-4 py-3">
              <UBadge :color="o.status === 'ORDER_STATUS_FINISHED' ? 'success' : 'neutral'" variant="subtle">{{ t(`admin.orders.statuses.${o.status}`) }}</UBadge>
            </td>
            <td class="px-4 py-3">{{ o.customer }}</td>
            <td class="px-4 py-3 text-right tabular-nums">{{ itemCount(o) }}</td>
            <td class="px-4 py-3 text-right whitespace-nowrap">{{ formatMoney(o.totalAmount) }}</td>
            <td class="max-w-56 truncate px-4 py-3 text-muted" :title="o.note">{{ o.note }}</td>
          </tr>
          <tr v-if="!loading && !items.length">
            <td colspan="7" class="px-4 py-10 text-center text-muted">{{ t('admin.common.empty') }}</td>
          </tr>
        </tbody>
        <tfoot>
          <tr class="border-t-2 border-line bg-subtle font-semibold">
            <td colspan="5" class="px-4 py-3 text-right">{{ t('admin.orders.sum') }}</td>
            <td class="px-4 py-3 text-right whitespace-nowrap">{{ formatMoney(sum) }}</td>
            <td />
          </tr>
        </tfoot>
      </table>
    </div>

    <div v-if="nextCursor" class="mt-4 flex justify-center">
      <UButton color="neutral" variant="outline" :loading="loading" @click="load({ reset: false })">{{ t('admin.common.loadMore') }}</UButton>
    </div>
  </div>
</template>
