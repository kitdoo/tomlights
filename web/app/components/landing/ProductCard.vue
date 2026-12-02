<script setup>
// Catalog card: photo, name, a few key characteristics, the price and a "+"
// that adds the product to the inquiry form. A family shows a row of buttons
// per variant axis (Snaga, Boja, ...) like the product page: the picked
// variant drives the photo, characteristics, price and what "+" adds. The
// whole card opens the product page (on the picked variant): the name's link
// is stretched over the card, the buttons sit above it.
import { assets } from '~/config/site.js'
import { CARD_DETAILS, CARD_DETAILS_MAX } from '~/config/catalog.js'

const { t } = useI18n()
const props = defineProps({
  item: { type: Object, required: true },
})

const { variants, current, axisRows, available, selected, pick } = useVariantPicker(() => props.item)

const to = computed(() => `/proizvodi/${current.value.slug || props.item.slug}`)
const images = computed(() => {
  const list = current.value.images?.length ? current.value.images : props.item.images || []
  return list.length ? list.slice(0, 2) : [{ path: assets.productPlaceholder, alt: props.item.name }]
})

// The picked variant's characteristics, without the axes the buttons show.
const keyDetails = computed(() => {
  const axes = new Set(axisRows.value.map((r) => r.axis))
  const all = (current.value.details || []).filter((d) => !axes.has(d.label))
  const picked = CARD_DETAILS.map((label) => all.find((d) => d.label === label)).filter(Boolean)
  return (picked.length ? picked : all).slice(0, CARD_DETAILS_MAX)
})
</script>

<template>
  <article
    class="group relative flex flex-col overflow-hidden rounded-lg border border-line bg-white transition-shadow hover:shadow-lg has-[a.card-link:focus-visible]:outline-2 has-[a.card-link:focus-visible]:outline-offset-2 has-[a.card-link:focus-visible]:outline-ink"
  >
    <div class="relative aspect-square overflow-hidden bg-subtle">
      <img
        :src="images[0].path"
        :alt="images[0].alt || item.name"
        class="size-full object-cover transition-opacity duration-300"
        :class="{ 'group-hover:opacity-0': images.length > 1 }"
        loading="lazy"
        decoding="async"
      >
      <img
        v-if="images.length > 1"
        :src="images[1].path"
        alt=""
        class="absolute inset-0 size-full object-cover opacity-0 transition-opacity duration-300 group-hover:opacity-100"
        loading="lazy"
        decoding="async"
      >
      <div v-if="current.discountPercentage" class="absolute left-3 top-3 rounded-sm bg-butter-300 px-2 py-1 text-sm font-bold text-ink">
        −{{ current.discountPercentage }}%
      </div>
    </div>

    <div class="flex flex-1 flex-col gap-3 p-4">
      <div>
        <h3 class="text-lg font-semibold leading-snug">
          <NuxtLink :to="to" class="card-link after:absolute after:inset-0 focus-visible:outline-none">{{ item.name }}</NuxtLink>
        </h3>
        <p v-if="current.shortDescription || item.shortDescription" class="mt-1 line-clamp-2 text-sm text-muted">
          {{ current.shortDescription || item.shortDescription }}
        </p>
      </div>

      <div v-if="axisRows.length" class="relative z-10 space-y-2">
        <div v-for="row in axisRows" :key="row.axis" role="group" :aria-label="row.axis">
          <p class="mb-1 text-xs uppercase tracking-wide text-muted">{{ row.axis }}</p>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="value in row.values"
              :key="value"
              type="button"
              class="rounded-md border px-2 py-1 text-xs font-medium transition-colors"
              :class="[
                selected(row.axis, value) ? 'border-ink bg-ink text-white' : 'border-line bg-white text-ink hover:border-ink',
                { 'opacity-50': !selected(row.axis, value) && !available(row.axis, value) },
              ]"
              :aria-pressed="selected(row.axis, value)"
              @click="pick(row.axis, value)"
            >
              {{ value }}
            </button>
          </div>
        </div>
      </div>

      <dl v-if="keyDetails.length" class="space-y-1 text-sm">
        <div v-for="d in keyDetails" :key="d.label" class="flex gap-1">
          <dt class="shrink-0 text-muted">{{ d.label }}:</dt>
          <dd class="truncate font-medium">{{ d.value }}</dd>
        </div>
      </dl>

      <div class="mt-auto flex flex-wrap items-end justify-between gap-x-3 gap-y-2 pt-1">
        <div>
          <p v-if="variants.length > 1" class="mb-1 text-xs uppercase tracking-wide text-muted">{{ t('product.variantCount', { n: variants.length }) }}</p>
          <PriceTag :item="current" />
        </div>
        <div class="relative z-10 min-w-0 max-w-full">
          <CardInquiry :item="item" :member="current" />
        </div>
      </div>
    </div>
  </article>
</template>
