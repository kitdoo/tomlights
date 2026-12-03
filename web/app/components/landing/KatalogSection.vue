<script setup>
import { CATEGORIES } from '~/config/catalog.js'

const { t } = useI18n()
const props = defineProps({
  initial: { type: Object, default: () => ({ items: [], nextCursor: '' }) },
})

// Kept across navigation: back from a product page shows the same tab and
// everything "Učitaj još" had loaded.
const { category, items, nextCursor } = useKatalogCategory()
// First visit: the page's server-rendered first page of all products.
if (items.value === null) {
  items.value = props.initial.items || []
  nextCursor.value = props.initial.nextCursor || ''
}
const loading = ref(false)
const failed = ref(false)

const tabs = computed(() => [
  { value: '', label: t('katalog.categories.all') },
  ...CATEGORIES.map((c) => ({ value: c, label: t(`katalog.categories.${c}`) })),
])

async function load({ reset }) {
  loading.value = true
  failed.value = false
  try {
    const res = await $fetch('/api/products', {
      query: { category: category.value || undefined, cursor: reset ? undefined : nextCursor.value },
    })
    items.value = reset ? res.items : [...items.value, ...res.items]
    nextCursor.value = res.nextCursor || ''
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

// Opened on a tab from a product page ("Za kompletan sistem"): load it.
onMounted(() => {
  if (!items.value.length) load({ reset: true })
})

function selectCategory(value) {
  if (value === category.value) return
  category.value = value
  load({ reset: true })
}
</script>

<template>
  <section id="katalog" class="scroll-mt-14 bg-subtle pt-28 pb-10 lg:pb-14">
    <div class="container-site">
      <div class="flex flex-wrap justify-center gap-2" role="group" :aria-label="t('nav.katalog')">
        <button
          v-for="tab in tabs"
          :key="tab.value || 'all'"
          type="button"
          class="rounded-md border px-5 py-2 text-base font-medium transition-colors"
          :class="category === tab.value ? 'border-ink bg-ink text-white' : 'border-line bg-white text-ink hover:border-ink'"
          :aria-pressed="category === tab.value"
          @click="selectCategory(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div>

      <p v-if="failed" class="mt-6 text-muted">{{ t('katalog.error') }}</p>
      <p v-else-if="!loading && !items.length" class="mt-6 text-muted">{{ t('katalog.empty') }}</p>

      <div class="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3" :class="{ 'opacity-60 transition-opacity': loading }">
        <ProductCard v-for="item in items" :key="item.id" :item="item" />
      </div>

      <div v-if="nextCursor" class="mt-6 flex justify-center">
        <UButton color="neutral" size="lg" :loading="loading" @click="load({ reset: false })">
          {{ t('katalog.loadMore') }}
        </UButton>
      </div>
    </div>
  </section>
</template>
