<script setup>
import { CATEGORIES } from '~/config/catalog.js'
import { assets } from '~/config/site.js'

definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
useHead({ title: () => `${t('admin.products.title')} | ${t('admin.title')}` })

// Select items cannot use '' as a value, hence the 'all' sentinel.
const ALL = 'all'
const filters = reactive({ category: ALL, published: ALL, q: '' })
const items = ref([])
const total = ref(0)
const nextCursor = ref('')
const loading = ref(false)

const categoryOptions = computed(() => [
  { value: ALL, label: t('admin.common.all') },
  ...CATEGORIES.map((c) => ({ value: c, label: t(`katalog.categories.${c}`) })),
])
const publishedOptions = computed(() => [
  { value: ALL, label: t('admin.common.all') },
  { value: 'true', label: t('admin.products.published') },
  { value: 'false', label: t('admin.products.unpublished') },
])
const canReorder = computed(() => filters.category === ALL && filters.published === ALL && !filters.q.trim())

async function load({ reset = true } = {}) {
  loading.value = true
  try {
    const res = await api('/api/admin/products', {
      query: {
        category: filters.category === ALL ? undefined : filters.category,
        published: filters.published === ALL ? undefined : filters.published,
        q: filters.q.trim() || undefined,
        cursor: reset ? undefined : nextCursor.value,
        limit: 100,
        withPrices: 1,
      },
    })
    items.value = reset ? res.items : [...items.value, ...res.items]
    total.value = res.total
    nextCursor.value = res.nextCursor
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    loading.value = false
  }
}

let searchTimer
watch(() => filters.q, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => load(), 300)
})
watch(() => [filters.category, filters.published], () => load())
onMounted(() => load())

// Drag-and-drop (also keyboard: move up/down buttons). After a move, rows
// are renumbered 10, 20, 30… and every product whose position changed is
// saved with its own Update.
const dragIndex = ref(-1)
const saving = ref(false)

function onDragStart(i) { dragIndex.value = i }
function onDrop(i) {
  if (dragIndex.value < 0 || dragIndex.value === i) return
  move(dragIndex.value, i)
  dragIndex.value = -1
}
// Featured products always list first (the backend sorts by featured, then
// position), so a row moves only within its own group.
async function move(from, to) {
  if (!canReorder.value || saving.value || to < 0 || to >= items.value.length) return
  if (!!items.value[from].featured !== !!items.value[to].featured) {
    toast.add({ title: t('admin.products.featuredFirst'), color: 'neutral' })
    return
  }
  const list = [...items.value]
  const [row] = list.splice(from, 1)
  list.splice(to, 0, row)
  items.value = list
  await persistOrder()
}
async function persistOrder() {
  saving.value = true
  try {
    for (const [i, p] of items.value.entries()) {
      const position = (i + 1) * 10
      if (p.sortPosition === position) continue
      const updated = await api(`/api/admin/products/${p.id}`, {
        method: 'PATCH',
        body: { fields: { sortPosition: position }, mask: ['sortPosition'], etag: p.etag },
      })
      items.value[i] = { ...p, sortPosition: updated.sortPosition, etag: updated.etag }
    }
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
    await load()
  } finally {
    saving.value = false
  }
}

// The star sets featured for the product's whole family; the list is
// reloaded because the order and the siblings' etags change.
async function toggleFeatured(p) {
  saving.value = true
  try {
    await api(`/api/admin/products/${p.id}`, {
      method: 'PATCH',
      body: { fields: { featured: !p.featured }, mask: ['featured'], etag: p.etag },
    })
    await load()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold">{{ t('admin.products.title') }} <span class="text-base font-normal text-muted">({{ total }})</span></h1>
      <div class="flex flex-wrap gap-2">
        <CatalogPdfActions />
        <UButton to="/admin/products/new" color="primary" icon="i-lucide-plus">{{ t('admin.products.new') }}</UButton>
      </div>
    </div>

    <div class="mt-4 grid gap-3 sm:grid-cols-3">
      <UInput v-model="filters.q" icon="i-lucide-search" :placeholder="t('admin.products.searchPlaceholder')" class="w-full" />
      <USelect v-model="filters.category" :items="categoryOptions" class="w-full" :aria-label="t('admin.products.category')" />
      <USelect v-model="filters.published" :items="publishedOptions" class="w-full" :aria-label="t('admin.products.filterPublished')" />
    </div>
    <p class="mt-3 text-sm text-muted">{{ canReorder ? t('admin.products.dragHint') : t('admin.products.dragDisabled') }}</p>

    <div class="mt-4 overflow-x-auto rounded-lg border border-line bg-white">
      <table class="w-full min-w-[760px] text-left text-sm">
        <thead class="border-b border-line bg-subtle text-xs uppercase tracking-wide text-muted">
          <tr>
            <th class="w-10 px-3 py-3" />
            <th class="w-10 px-1 py-3"><span class="sr-only">{{ t('admin.products.featured') }}</span></th>
            <th class="px-3 py-3">{{ t('admin.products.thumbnail') }}</th>
            <th class="px-3 py-3">{{ t('admin.products.name') }}</th>
            <th class="px-3 py-3">{{ t('admin.products.category') }}</th>
            <th class="px-3 py-3 text-right">{{ t('admin.products.currentPrice') }}</th>
            <th class="px-3 py-3">{{ t('admin.products.discount') }}</th>
            <th class="px-3 py-3">{{ t('admin.products.published') }}</th>
            <th class="px-3 py-3 text-right">{{ t('admin.products.sortPosition') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(p, i) in items"
            :key="p.id"
            class="border-b border-line last:border-0 hover:bg-subtle"
            :class="{ 'opacity-50': dragIndex === i }"
            :draggable="canReorder && !saving"
            @dragstart="onDragStart(i)"
            @dragover.prevent
            @drop="onDrop(i)"
            @dragend="dragIndex = -1"
          >
            <td class="px-2 py-2">
              <div v-if="canReorder" class="flex flex-col items-center">
                <button type="button" class="text-muted hover:text-ink disabled:opacity-30" :disabled="i === 0 || saving" :aria-label="t('admin.products.moveUp')" @click="move(i, i - 1)">
                  <UIcon name="i-lucide-chevron-up" class="size-4" />
                </button>
                <UIcon name="i-lucide-grip-vertical" class="size-4 cursor-grab text-muted" />
                <button type="button" class="text-muted hover:text-ink disabled:opacity-30" :disabled="i === items.length - 1 || saving" :aria-label="t('admin.products.moveDown')" @click="move(i, i + 1)">
                  <UIcon name="i-lucide-chevron-down" class="size-4" />
                </button>
              </div>
            </td>
            <td class="px-1 py-2 text-center">
              <button
                type="button"
                class="rounded p-1 transition-colors disabled:opacity-40"
                :class="p.featured ? 'text-butter-500 hover:text-butter-600' : 'text-muted/40 hover:text-muted'"
                :title="t(p.featured ? 'admin.products.featuredUntoggle' : 'admin.products.featuredToggle')"
                :aria-label="t(p.featured ? 'admin.products.featuredUntoggle' : 'admin.products.featuredToggle')"
                :aria-pressed="!!p.featured"
                :disabled="saving"
                @click="toggleFeatured(p)"
              >
                <StarIcon :filled="!!p.featured" class="size-5" />
              </button>
            </td>
            <td class="px-3 py-2">
              <img :src="p.images?.[0]?.path || assets.productPlaceholder" alt="" class="size-12 rounded-md border border-line object-cover" />
            </td>
            <td class="px-3 py-2">
              <NuxtLink :to="`/admin/products/${p.id}`" class="inline-flex items-center gap-1.5 font-medium hover:underline">
                <UIcon v-if="p.familyId" name="i-lucide-layers" class="size-4 shrink-0 text-muted" :title="t('admin.variants.variant')" />
                {{ productDisplayName(p) }}
              </NuxtLink>
              <p v-if="p.sku" class="text-xs text-muted">{{ p.sku }}</p>
            </td>
            <td class="px-3 py-2">{{ t(`katalog.categories.${p.category}`) }}</td>
            <td class="px-3 py-2 text-right whitespace-nowrap">
              <span v-if="p.priceOnRequest" class="text-muted">{{ t('katalog.priceOnRequest') }}</span>
              <span v-else-if="p.priceAmount">{{ formatMoney(p.priceAmount) }}</span>
              <span v-else class="text-muted">{{ t('admin.prices.noPrice') }}</span>
            </td>
            <td class="px-3 py-2">
              <UBadge v-if="p.discountPercentage" color="primary" variant="solid" class="text-ink">−{{ p.discountPercentage }}%</UBadge>
            </td>
            <td class="px-3 py-2">
              <UBadge :color="p.published ? 'success' : 'neutral'" variant="subtle">{{ p.published ? t('admin.common.yes') : t('admin.common.no') }}</UBadge>
            </td>
            <td class="px-3 py-2 text-right tabular-nums">{{ p.sortPosition }}</td>
          </tr>
          <tr v-if="!loading && !items.length">
            <td colspan="9" class="px-3 py-10 text-center text-muted">{{ t('admin.common.empty') }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="nextCursor" class="mt-4 flex justify-center">
      <UButton color="neutral" variant="outline" :loading="loading" @click="load({ reset: false })">{{ t('admin.common.loadMore') }}</UButton>
    </div>
  </div>
</template>
