<script setup>
// Catalog card: photo, name, a few key characteristics, the price and a "+"
// that adds the product to the inquiry form. A family shows a row of buttons
// per variant axis (Snaga, Boja, ...) like the product page: the picked
// variant drives the photo, characteristics, price and what "+" adds. The
// whole card opens the product page (on the picked variant): the name's link
// is stretched over the card, the buttons sit above it.
//
// Photos: on a mouse the second photo fades in on hover and is only loaded
// once the card is hovered; on touch screens (no hover) the photos are a
// swipe gallery with dots, so the other photos can be seen at all. Photos
// come scaled as WebP (composables/productImage.js).
import { assets } from '~/config/site.js'
import { CARD_DETAILS, CARD_DETAILS_MAX } from '~/config/catalog.js'

const MAX_PHOTOS = 5

const { t } = useI18n()
const props = defineProps({
  item: { type: Object, required: true },
})

const { current, axisRows, available, selected, pick, varies } = useVariantPicker(() => props.item)

const to = computed(() => `/proizvodi/${current.value.slug || props.item.slug}`)
const images = computed(() => {
  const list = current.value.images?.length ? current.value.images : props.item.images || []
  return list.length ? list.slice(0, MAX_PHOTOS) : [{ path: assets.productPlaceholder, alt: props.item.name }]
})
const SIZES = '(min-width: 1024px) 400px, (min-width: 640px) 50vw, 100vw'

// Mouse or touch: decided after mount (SSR renders the swipe gallery, which
// shows the same first photo).
const canHover = ref(false)
const hovered = ref(false)
// The first photo fades out only once the second has loaded: until then the
// grey placeholder background would show through.
const secondReady = ref(false)
onMounted(() => {
  canHover.value = window.matchMedia('(hover: hover) and (pointer: fine)').matches
})

// Swipe gallery position, for the dots; back to the first photo when the
// picked variant changes the photos.
const track = ref(null)
const slide = ref(0)
function onScroll() {
  const el = track.value
  if (el) slide.value = Math.round(el.scrollLeft / el.clientWidth)
}
// Watched by paths: a recomputed list with the same photos changes nothing.
watch(() => images.value.map((img) => img.path).join('|'), () => {
  secondReady.value = false
  slide.value = 0
  track.value?.scrollTo({ left: 0 })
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
    @mouseenter="hovered = true"
  >
    <div class="relative aspect-square overflow-hidden bg-subtle">
      <template v-if="canHover || images.length === 1">
        <img
          :src="imageSrc(images[0].path, 800)"
          :srcset="imageSrcset(images[0].path)"
          :sizes="SIZES"
          :alt="images[0].alt || item.name"
          class="size-full object-cover transition-opacity duration-300"
          :class="{ 'group-hover:opacity-0': secondReady }"
          loading="lazy"
          decoding="async"
        >
        <img
          v-if="images.length > 1 && hovered"
          :key="images[1].path"
          :src="imageSrc(images[1].path, 800)"
          :srcset="imageSrcset(images[1].path)"
          :sizes="SIZES"
          alt=""
          class="absolute inset-0 size-full object-cover opacity-0 transition-opacity duration-300"
          :class="{ 'group-hover:opacity-100': secondReady }"
          decoding="async"
          @load="secondReady = true"
        >
      </template>
      <template v-else>
        <!-- Touch: swipe gallery above the card's stretched link; a tap on a photo still opens the product. -->
        <div
          ref="track"
          class="relative z-10 flex size-full snap-x snap-mandatory overflow-x-auto overscroll-x-contain [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          @scroll.passive="onScroll"
        >
          <NuxtLink
            v-for="(img, i) in images"
            :key="img.path + i"
            :to="to"
            tabindex="-1"
            aria-hidden="true"
            class="size-full shrink-0 snap-center"
          >
            <img
              :src="imageSrc(img.path, 800)"
              :srcset="imageSrcset(img.path)"
              :sizes="SIZES"
              :alt="i === 0 ? img.alt || item.name : ''"
              class="size-full object-cover"
              loading="lazy"
              decoding="async"
              draggable="false"
            >
          </NuxtLink>
        </div>
        <div class="pointer-events-none absolute inset-x-0 bottom-2 z-20 flex justify-center gap-1.5" aria-hidden="true">
          <span
            v-for="(img, i) in images"
            :key="img.path + i"
            class="size-1.5 rounded-full shadow-sm transition-colors"
            :class="i === slide ? 'bg-ink' : 'bg-white/80'"
          />
        </div>
      </template>
      <div v-if="current.discountPercentage" class="pointer-events-none absolute left-3 top-3 z-20 rounded-sm bg-butter-300 px-2 py-1 text-sm font-bold text-ink">
        −{{ current.discountPercentage }}%
      </div>
      <div
        v-if="item.featured"
        class="pointer-events-none absolute right-3 top-3 z-20 flex items-center gap-1 rounded-sm bg-ink px-2 py-1 text-xs font-semibold text-white"
        :title="t('katalog.featuredHint')"
      >
        <StarIcon filled class="size-3.5 text-butter-300" />
        {{ t('katalog.featured') }}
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
          <dd class="min-w-0 font-medium">
            <span v-if="varies(d.label)" class="-my-px inline-block rounded-md border border-line px-1.5">{{ d.value }}</span>
            <template v-else>{{ d.value }}</template>
          </dd>
        </div>
      </dl>

      <div class="mt-auto flex flex-wrap items-end justify-between gap-x-3 gap-y-2 pt-1">
        <div>
          <PriceTag :item="current" />
        </div>
        <div class="relative z-10 min-w-0 max-w-full">
          <CardInquiry :item="item" :member="current" />
        </div>
      </div>
    </div>
  </article>
</template>
