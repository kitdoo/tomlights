<script setup>
// Catalog-style product picker for order lines: a modal with name search,
// the landing page's category buttons and a card grid. Several products can
// be selected and added at once; emits 'pick' with the selected products.
import { CATEGORIES } from '~/config/catalog.js'
import { assets } from '~/config/site.js'

const PAGE_SIZE = 24

const { t } = useI18n()
const { api } = useAdminApi()
const props = defineProps({
  // Product ids already on the order, marked on their cards.
  inOrder: { type: Array, default: () => [] },
})
const emit = defineEmits(['pick'])

const open = ref(false)
const q = ref('')
const category = ref('')
const items = ref([])
const nextCursor = ref('')
const loading = ref(false)
const failed = ref(false)
// id -> product, so a selection survives changing the search or category.
const selected = ref(new Map())

const tabs = computed(() => [
  { value: '', label: t('katalog.categories.all') },
  ...CATEGORIES.map((c) => ({ value: c, label: t(`katalog.categories.${c}`) })),
])
const inOrderIds = computed(() => new Set(props.inOrder))

let requestId = 0
async function load({ reset }) {
  const id = ++requestId
  loading.value = true
  failed.value = false
  try {
    const res = await api('/api/admin/products', {
      query: {
        q: q.value.trim() || undefined,
        category: category.value || undefined,
        cursor: reset ? undefined : nextCursor.value,
        limit: PAGE_SIZE,
        withPrices: 1,
      },
    })
    if (id !== requestId) return
    items.value = reset ? res.items : [...items.value, ...res.items]
    nextCursor.value = res.nextCursor || ''
  } catch {
    if (id === requestId) failed.value = true
  } finally {
    if (id === requestId) loading.value = false
  }
}

let timer
watch(q, () => {
  clearTimeout(timer)
  timer = setTimeout(() => load({ reset: true }), 250)
})
watch(category, () => load({ reset: true }))
watch(open, (value) => {
  if (!value) return
  q.value = ''
  category.value = ''
  selected.value = new Map()
  load({ reset: true })
})

function toggle(p) {
  const next = new Map(selected.value)
  if (next.has(p.id)) next.delete(p.id)
  else next.set(p.id, p)
  selected.value = next
}

function confirm() {
  emit('pick', [...selected.value.values()])
  open.value = false
}

const image = (p) => p.images?.[0]?.path || assets.productPlaceholder
</script>

<template>
  <div>
    <UButton icon="i-lucide-plus" color="neutral" variant="outline" @click="open = true">
      {{ t('admin.orders.addProducts') }}
    </UButton>

    <UModal
      v-model:open="open"
      :title="t('admin.orders.pickerTitle')"
      :ui="{ content: 'sm:max-w-6xl h-[90dvh]', body: 'flex-1' }"
    >
      <template #body>
        <div class="space-y-4">
          <UInput
            v-model="q"
            icon="i-lucide-search"
            :placeholder="t('admin.orders.productSearch')"
            size="lg"
            class="w-full"
            autofocus
          />
          <div class="flex flex-wrap justify-center gap-2" role="group" :aria-label="t('admin.orders.product')">
            <button
              v-for="tab in tabs"
              :key="tab.value || 'all'"
              type="button"
              class="rounded-md border px-4 py-1.5 text-sm font-medium transition-colors"
              :class="category === tab.value ? 'border-ink bg-ink text-white' : 'border-line bg-white text-ink hover:border-ink'"
              :aria-pressed="category === tab.value"
              @click="category = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>

          <p v-if="failed" class="text-muted">{{ t('admin.common.error') }}</p>
          <p v-else-if="!loading && !items.length" class="text-muted">{{ t('admin.common.empty') }}</p>

          <div
            class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
            :class="{ 'opacity-60 transition-opacity': loading }"
          >
            <button
              v-for="p in items"
              :key="p.id"
              type="button"
              class="relative flex flex-col overflow-hidden rounded-lg border bg-white text-left transition"
              :class="selected.has(p.id) ? 'border-ink ring-2 ring-ink' : 'border-line hover:border-ink'"
              :aria-pressed="selected.has(p.id)"
              @click="toggle(p)"
            >
              <img :src="image(p)" :alt="productDisplayName(p)" class="aspect-square w-full bg-subtle object-cover" loading="lazy" decoding="async" />
              <span
                class="absolute right-2 top-2 flex size-6 items-center justify-center rounded-full border"
                :class="selected.has(p.id) ? 'border-ink bg-ink text-white' : 'border-line bg-white/90'"
              >
                <UIcon v-if="selected.has(p.id)" name="i-lucide-check" class="size-4" />
              </span>
              <span class="absolute left-2 top-2 flex flex-col items-start gap-1">
                <UBadge v-if="inOrderIds.has(p.id)" color="neutral" variant="solid" size="sm">{{ t('admin.orders.inOrder') }}</UBadge>
                <UBadge v-if="!p.published" color="neutral" variant="outline" size="sm" class="bg-white">{{ t('admin.orders.unpublished') }}</UBadge>
              </span>
              <span class="flex flex-1 flex-col gap-1 p-3">
                <span class="text-sm font-semibold leading-snug">{{ productDisplayName(p) }}</span>
                <span v-if="p.sku" class="text-xs text-muted">{{ p.sku }}</span>
                <span class="mt-auto pt-1 text-sm">
                  <template v-if="p.priceAmount">
                    <span class="font-semibold">{{ formatMoney(p.priceAmount) }}</span>
                    <span v-if="p.discountPercentage" class="ml-1 text-xs text-muted line-through">{{ formatMoney(p.regularPriceAmount) }}</span>
                  </template>
                  <span v-else class="text-muted">{{ t('katalog.priceOnRequest') }}</span>
                </span>
              </span>
            </button>
          </div>

          <div v-if="nextCursor" class="flex justify-center">
            <UButton color="neutral" variant="outline" :loading="loading" @click="load({ reset: false })">
              {{ t('admin.common.loadMore') }}
            </UButton>
          </div>
        </div>
      </template>

      <template #footer>
        <div class="flex w-full items-center justify-between gap-3">
          <span class="text-sm text-muted">{{ t('admin.orders.selectedCount', { n: selected.size }) }}</span>
          <div class="flex gap-2">
            <UButton color="neutral" variant="ghost" @click="open = false">{{ t('admin.common.cancel') }}</UButton>
            <UButton color="primary" :disabled="!selected.size" @click="confirm">
              {{ t('admin.orders.addSelected', { n: selected.size }) }}
            </UButton>
          </div>
        </div>
      </template>
    </UModal>
  </div>
</template>
