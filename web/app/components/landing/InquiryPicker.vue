<script setup>
// "+ Dodaj proizvode" in the inquiry form: a modal with the whole catalog
// (every family variant is its own card), name/SKU search and the catalog's
// category buttons. Several products can be selected and added at once; the
// price is shown exactly as on the catalog card (PriceTag).
import { CATEGORIES } from '~/config/catalog.js'

const { t } = useI18n()
const { skus, addProducts } = useInquiry()
const emit = defineEmits(['added'])

const open = ref(false)
const q = ref('')
const category = ref('')
const products = ref([])
const loading = ref(false)
const failed = ref(false)
// sku -> product, so a selection survives changing the search or category.
const selected = ref(new Map())

const tabs = computed(() => [
  { value: '', label: t('katalog.categories.all') },
  ...CATEGORIES.map((c) => ({ value: c, label: t(`katalog.categories.${c}`) })),
])

async function load() {
  if (products.value.length) return
  loading.value = true
  failed.value = false
  try {
    const res = await $fetch('/api/catalog-all')
    products.value = (res.items || []).flatMap((item) => {
      const members = item.variants?.length ? item.variants : [item]
      return members.filter((m) => m.sku).map((m) => ({
        ...inquiryProduct(m, item),
        category: item.category,
        search: `${item.name} ${variantLabel(item, m)} ${m.sku}`.toLowerCase(),
      }))
    })
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const visible = computed(() => {
  const words = q.value.trim().toLowerCase().split(/\s+/).filter(Boolean)
  return products.value.filter((p) =>
    (!category.value || p.category === category.value) && words.every((w) => p.search.includes(w)))
})

watch(open, (value) => {
  if (!value) return
  q.value = ''
  category.value = ''
  selected.value = new Map()
  load()
})

function toggle(p) {
  const next = new Map(selected.value)
  if (next.has(p.sku)) next.delete(p.sku)
  else next.set(p.sku, p)
  selected.value = next
}

function confirm() {
  const rows = addProducts([...selected.value.values()].map(({ category: _c, search: _s, ...p }) => p))
  open.value = false
  emit('added', rows)
}
</script>

<template>
  <div>
    <UButton color="neutral" variant="outline" icon="i-lucide-plus" @click="open = true">
      {{ t('inquiry.addProducts') }}
    </UButton>

    <UModal
      v-model:open="open"
      :title="t('inquiry.pickerTitle')"
      :ui="{ content: 'sm:max-w-6xl h-[90dvh]', body: 'flex-1' }"
    >
      <template #body>
        <div class="space-y-4">
          <UInput
            v-model="q"
            icon="i-lucide-search"
            :placeholder="t('inquiry.pickerSearch')"
            size="lg"
            class="w-full"
            autofocus
          />
          <div class="flex flex-wrap justify-center gap-2" role="group" :aria-label="t('inquiry.products')">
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

          <p v-if="failed" class="text-muted">{{ t('katalog.error') }}</p>
          <p v-else-if="loading" class="text-muted">{{ t('inquiry.pickerLoading') }}</p>
          <p v-else-if="!visible.length" class="text-muted">{{ t('inquiry.pickerEmpty') }}</p>

          <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
            <button
              v-for="p in visible"
              :key="p.sku"
              type="button"
              class="relative flex flex-col overflow-hidden rounded-lg border bg-white text-left transition"
              :class="selected.has(p.sku) ? 'border-ink ring-2 ring-ink' : 'border-line hover:border-ink'"
              :aria-pressed="selected.has(p.sku)"
              @click="toggle(p)"
            >
              <img :src="imageSrc(p.image, 400)" :alt="p.name" class="aspect-square w-full bg-subtle object-cover" loading="lazy" decoding="async">
              <span
                class="absolute right-2 top-2 flex size-6 items-center justify-center rounded-full border"
                :class="selected.has(p.sku) ? 'border-ink bg-ink text-white' : 'border-line bg-white/90'"
              >
                <UIcon v-if="selected.has(p.sku)" name="i-lucide-check" class="size-4" />
              </span>
              <span v-if="p.discountPercentage" class="absolute left-2 top-2 rounded-sm bg-butter-300 px-2 py-1 text-xs font-bold text-ink">
                −{{ p.discountPercentage }}%
              </span>
              <span class="flex flex-1 flex-col gap-1 p-3">
                <UBadge v-if="skus.has(p.sku)" color="neutral" variant="solid" size="sm" class="self-start">{{ t('inquiry.inForm') }}</UBadge>
                <span class="text-sm font-semibold leading-snug">{{ p.name }}</span>
                <span class="font-mono text-xs text-muted">{{ p.sku }}</span>
                <PriceTag :item="p" class="mt-auto pt-2" />
              </span>
            </button>
          </div>
        </div>
      </template>

      <template #footer>
        <div class="flex w-full items-center justify-between gap-3">
          <span class="text-sm text-muted">{{ t('inquiry.selectedCount', { n: selected.size }) }}</span>
          <div class="flex gap-2">
            <UButton color="neutral" variant="ghost" @click="open = false">{{ t('inquiry.cancel') }}</UButton>
            <UButton color="neutral" :disabled="!selected.size" @click="confirm">
              {{ t('inquiry.addSelected', { n: selected.size }) }}
            </UButton>
          </div>
        </div>
      </template>
    </UModal>
  </div>
</template>
