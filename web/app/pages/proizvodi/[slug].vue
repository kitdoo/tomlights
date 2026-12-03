<script setup>
// Product page: every photo, the variant picker with the selected variant's
// price and code, all its technical characteristics, and the inquiry
// section ("Dodaj u upit" adds the selected SKU to the inquiry drawer). Any member's
// slug opens the family with that member selected; the canonical URL is the
// family head's.
import { assets, contacts } from '~/config/site.js'
import { sortDetails } from '~/config/catalog.js'

const { t, tm, rt } = useI18n()
const route = useRoute()
const config = useRuntimeConfig()
const requestURL = useRequestURL()
const absolute = (path) => new URL(path, config.public.siteUrl || requestURL.origin).toString()

const slug = computed(() => String(route.params.slug))
const { data, error } = await useFetch(() => `/api/products/${slug.value}`, { key: () => `product-${slug.value}` })
if (error.value || !data.value) {
  const status = error.value?.statusCode === 404 ? 404 : 502
  throw createError({ statusCode: status, statusMessage: status === 404 ? 'Product not found' : 'Catalog unavailable', fatal: true })
}

const item = computed(() => data.value.item)
const { variants, current, axisRows, available, selected, pick, varies } = useVariantPicker(item, () => data.value.variantId)

// The address follows the selected variant, so a shared link opens it.
// Rewritten in place: the family is already loaded, nothing to refetch.
function onSelect(changed) {
  if (!changed) return
  activeImage.value = 0
  if (import.meta.client) window.history.replaceState(window.history.state, '', `/proizvodi/${current.value.slug}${window.location.search}`)
}
const choose = (axis, value) => onSelect(pick(axis, value))

// Photos: the variant's own, else the family's.
const images = computed(() => {
  const list = current.value.images?.length ? current.value.images : item.value.images || []
  return list.length ? list : [{ path: assets.productPlaceholder, alt: item.value.name }]
})
const activeImage = ref(0)
const lightbox = ref(-1)
const lightboxImages = computed(() => images.value.map((img) => ({ src: img.path, alt: img.alt || item.value.name })))

const details = computed(() => sortDetails(current.value.details || []))
// The spec list leaves out what the variant buttons already show.
const specs = computed(() => {
  const picked = new Set(axisRows.value.map((r) => r.axis))
  return details.value.filter((d) => !picked.has(d.label))
})
const displayName = computed(() => [item.value.name, variantLabel(item.value, current.value)].filter(Boolean).join(' · '))
const categoryLabel = computed(() => t(`katalog.categories.${item.value.category}`))

// Inquiry ---------------------------------------------------------------
// "Dodaj u upit" adds the selected variant and opens the inquiry drawer.
const { requestQuote } = useInquiry()
const orderSteps = computed(() => tm('product.orderSteps').map((s) => rt(s)))

// "Za kompletan sistem": a category opens the landing catalog on its tab.
const RELATED_ICONS = {
  PRODUCT_CATEGORY_LIGHTS: 'i-lucide-lamp-ceiling',
  PRODUCT_CATEGORY_TRACKS: 'i-lucide-minus',
  PRODUCT_CATEGORY_OTHER: 'i-lucide-plug',
  PRODUCT_CATEGORY_CONTROL: 'i-lucide-smartphone',
}
const { openCategory } = useKatalogCategory()

// SEO -------------------------------------------------------------------
const canonical = computed(() => absolute(`/proizvodi/${item.value.slug}`))
const description = computed(() => {
  if (current.value.shortDescription || item.value.shortDescription) return current.value.shortDescription || item.value.shortDescription
  return details.value.slice(0, 4).map((d) => `${d.label}: ${d.value}`).join(', ')
})

useSeoMeta({
  title: () => `${displayName.value} | TOM lights`,
  description,
  ogTitle: displayName,
  ogDescription: description,
  ogType: 'product',
  ogLocale: 'sr_RS',
  ogUrl: canonical,
  ogImage: () => absolute(images.value[0].path),
  twitterCard: 'summary_large_image',
})

function ldOffer(p) {
  if (p.priceOnRequest || !p.priceAmount) return undefined
  return {
    '@type': 'Offer',
    priceCurrency: 'RSD',
    price: (Number(p.priceAmount) / 100).toFixed(2),
    availability: 'https://schema.org/InStock',
    url: absolute(`/proizvodi/${p.slug}`),
  }
}
function ldProduct(p, name) {
  return {
    '@type': 'Product',
    name,
    description: p.shortDescription || item.value.shortDescription || undefined,
    sku: p.sku || undefined,
    image: (p.images?.length ? p.images : item.value.images || []).map((img) => absolute(img.path)),
    brand: { '@type': 'Brand', name: contacts.brand },
    category: categoryLabel.value,
    additionalProperty: sortDetails(p.details || []).map((d) => ({ '@type': 'PropertyValue', name: d.label, value: d.value })),
    offers: ldOffer(p),
  }
}
const ldMain = computed(() => {
  if (!variants.value.length) return ldProduct(item.value, item.value.name)
  return {
    '@type': 'ProductGroup',
    name: item.value.name,
    description: item.value.shortDescription || undefined,
    productGroupID: item.value.slug,
    url: canonical.value,
    brand: { '@type': 'Brand', name: contacts.brand },
    hasVariant: variants.value.map((v) => ldProduct(v, [item.value.name, variantLabel(item.value, v)].filter(Boolean).join(' · '))),
  }
})

useHead({
  link: [{ rel: 'canonical', href: canonical }],
  script: [{
    type: 'application/ld+json',
    innerHTML: () => JSON.stringify({
      '@context': 'https://schema.org',
      '@graph': [
        ldMain.value,
        {
          '@type': 'BreadcrumbList',
          itemListElement: [
            { '@type': 'ListItem', position: 1, name: t('nav.home'), item: absolute('/') },
            { '@type': 'ListItem', position: 2, name: t('nav.katalog'), item: absolute('/#katalog') },
            { '@type': 'ListItem', position: 3, name: item.value.name, item: canonical.value },
          ],
        },
      ],
    }),
  }],
})
</script>

<template>
  <div>
    <PageHeader />
    <main class="bg-white">
      <div class="container-site py-6 lg:py-10">
        <nav :aria-label="t('product.breadcrumbs')" class="text-sm text-muted">
          <ol class="flex flex-wrap items-center gap-1.5">
            <li><NuxtLink to="/" class="hover:text-ink">{{ t('nav.home') }}</NuxtLink></li>
            <li aria-hidden="true">/</li>
            <li><NuxtLink to="/#katalog" class="hover:text-ink">{{ t('nav.katalog') }}</NuxtLink></li>
            <li aria-hidden="true">/</li>
            <li class="text-ink" aria-current="page">{{ item.name }}</li>
          </ol>
        </nav>

        <div class="mt-6 grid gap-8 lg:grid-cols-2 lg:gap-12">
          <!-- Gallery: narrower on tablets, where it sits above the text -->
          <div class="mx-auto w-full sm:max-w-md lg:max-w-none">
            <button
              type="button"
              class="relative block aspect-square w-full overflow-hidden rounded-lg border border-line bg-subtle"
              :aria-label="t('product.zoom')"
              @click="lightbox = activeImage"
            >
              <img
                :src="imageSrc(images[activeImage]?.path, 800)"
                :srcset="imageSrcset(images[activeImage]?.path)"
                sizes="(min-width: 1280px) 600px, (min-width: 1024px) 50vw, (min-width: 640px) 448px, 100vw"
                :alt="images[activeImage]?.alt || displayName"
                class="size-full object-cover"
                loading="eager"
                fetchpriority="high"
              >
              <span v-if="current.discountPercentage" class="absolute left-3 top-3 rounded-sm bg-butter-300 px-2 py-1 text-sm font-bold text-ink">
                −{{ current.discountPercentage }}%
              </span>
            </button>
            <div v-if="images.length > 1" class="mt-3 grid grid-cols-5 gap-2">
              <button
                v-for="(img, i) in images"
                :key="img.path + i"
                type="button"
                class="aspect-square overflow-hidden rounded-md border-2 bg-subtle"
                :class="i === activeImage ? 'border-ink' : 'border-transparent hover:border-line'"
                :aria-label="t('katalog.imageOf', { n: i + 1, total: images.length })"
                :aria-pressed="i === activeImage"
                @click="activeImage = i"
              >
                <img :src="imageSrc(img.path, 160)" alt="" class="size-full object-cover" loading="lazy" decoding="async">
              </button>
            </div>
          </div>

          <!-- Summary -->
          <div>
            <p class="text-sm font-medium uppercase tracking-wide text-muted">{{ categoryLabel }}</p>
            <h1 class="text-section mt-2">{{ item.name }}</h1>
            <p v-if="current.shortDescription || item.shortDescription" class="mt-4 text-lg leading-relaxed text-muted">
              {{ current.shortDescription || item.shortDescription }}
            </p>

            <section v-if="specs.length" class="mt-6">
              <h2 class="text-lg font-semibold">{{ t('product.specs') }}</h2>
              <dl class="mt-3 divide-y divide-line border-y border-line">
                <div v-for="d in specs" :key="d.label" class="flex justify-between gap-4 py-2.5">
                  <dt class="text-muted">{{ d.label }}</dt>
                  <dd class="text-right font-medium">
                    <span v-if="varies(d.label)" class="-my-0.5 inline-block rounded-md border border-line px-2 py-0.5">{{ d.value }}</span>
                    <template v-else>{{ d.value }}</template>
                  </dd>
                </div>
                <!-- The product code, last -->
                <div v-if="current.sku" class="flex justify-between gap-4 py-2.5">
                  <dt class="text-muted">{{ t('print.cenovnik.sku') }}</dt>
                  <dd class="text-right font-mono text-sm font-medium">{{ current.sku }}</dd>
                </div>
              </dl>
            </section>

            <div v-if="axisRows.length" class="mt-6 space-y-4">
              <div v-for="row in axisRows" :key="row.axis" role="group" :aria-label="row.axis">
                <p class="mb-2 text-xs uppercase tracking-wide text-muted">{{ row.axis }}</p>
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="value in row.values"
                    :key="value"
                    type="button"
                    class="rounded-md border px-3 py-1.5 font-medium transition-colors"
                    :class="[
                      selected(row.axis, value) ? 'border-ink bg-ink text-white' : 'border-line bg-white text-ink hover:border-ink',
                      { 'opacity-50': !selected(row.axis, value) && !available(row.axis, value) },
                    ]"
                    :aria-pressed="selected(row.axis, value)"
                    @click="choose(row.axis, value)"
                  >
                    {{ value }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Price on the left, "Dodaj u upit" on the right, under the thumb. A
                 line above it only after the variant buttons: right under the
                 characteristics their own bottom line is enough. -->
            <div class="mt-6 flex flex-wrap items-center justify-between gap-x-6 gap-y-4" :class="{ 'border-t border-line pt-6': axisRows.length }">
              <div>
                <PriceTag :item="current" />
                <p v-if="!current.priceOnRequest && current.priceAmount" class="mt-1 text-xs text-muted">{{ t('product.vatIncluded') }}</p>
              </div>
              <div class="ml-auto flex items-center gap-1">
                <!-- How ordering works, in brief: on hover, or a tap on touch screens -->
                <UPopover mode="hover" enable-touch :open-delay="100" :close-delay="150" :content="{ side: 'bottom', align: 'end' }">
                  <button type="button" class="p-2 text-muted transition-colors hover:text-ink" :aria-label="t('product.howToOrder')">
                    <UIcon name="i-lucide-circle-help" class="size-6" />
                  </button>
                  <template #content>
                    <div class="max-w-xs p-4 text-left text-sm">
                      <p class="font-semibold">{{ t('product.howToOrder') }}</p>
                      <ol class="mt-2 space-y-1.5 text-muted">
                        <li v-for="(step, i) in orderSteps" :key="i" class="flex gap-2">
                          <span class="font-semibold text-ink">{{ i + 1 }}.</span><span>{{ step }}</span>
                        </li>
                      </ol>
                    </div>
                  </template>
                </UPopover>
                <UButton color="neutral" size="xl" icon="i-lucide-plus" @click="requestQuote(inquiryProduct(current, item))">
                  {{ t('product.requestQuote') }}
                </UButton>
              </div>
            </div>

          </div>
        </div>

        <!-- Categories that complete the system: open the catalog on that tab -->
        <section v-if="data.related?.length" class="mt-14">
          <h2 class="text-xl font-semibold">{{ t('product.relatedTitle') }}</h2>
          <ul class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            <li v-for="c in data.related" :key="c">
              <a
                href="/#katalog"
                class="flex h-full items-center gap-4 rounded-lg border border-line bg-white p-4 transition-colors hover:border-ink"
                @click.prevent="openCategory(c)"
              >
                <UIcon :name="RELATED_ICONS[c]" class="size-7 shrink-0 text-muted" />
                <span class="min-w-0 flex-1">
                  <span class="block font-semibold">{{ t(`katalog.categories.${c}`) }}</span>
                  <span class="mt-0.5 block text-sm text-muted">{{ t(`product.related.${c}`) }}</span>
                </span>
                <UIcon name="i-lucide-arrow-right" class="size-5 shrink-0 text-muted" />
              </a>
            </li>
          </ul>
        </section>
      </div>
    </main>
    <SiteFooter />
    <ImageLightbox v-model:index="lightbox" :images="lightboxImages" plain />
  </div>
</template>
