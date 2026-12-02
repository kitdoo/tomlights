<script setup>
// Product page: every photo, the variant picker with the selected variant's
// price and code, all its technical characteristics, and the inquiry
// section ("Zatražite ponudu" fills the selected SKU into its form). Any member's
// slug opens the family with that member selected; the canonical URL is the
// family head's.
import { assets, contacts, telHref } from '~/config/site.js'
import { sortDetails } from '~/config/catalog.js'

const { t } = useI18n()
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
const { variants, current, axisRows, available, selected, pick } = useVariantPicker(item, () => data.value.variantId)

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
// "Zatražite ponudu" adds the selected variant to the form below.
const { requestQuote } = useInquiry()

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
          <!-- Gallery -->
          <div>
            <button
              type="button"
              class="relative block aspect-square w-full overflow-hidden rounded-lg border border-line bg-subtle"
              :aria-label="t('product.zoom')"
              @click="lightbox = activeImage"
            >
              <img
                :src="images[activeImage]?.path"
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
                <img :src="img.path" alt="" class="size-full object-cover" loading="lazy">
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

            <div class="mt-6 border-t border-line pt-6">
              <PriceTag :item="current" />
              <p v-if="current.sku" class="mt-2 flex flex-wrap items-center gap-x-2 text-sm text-muted">
                {{ t('print.cenovnik.sku') }}:
                <span class="font-mono font-medium text-ink">{{ current.sku }}</span>
              </p>
            </div>

            <div class="mt-6">
              <UButton color="neutral" size="xl" icon="i-lucide-message-square-text" @click="requestQuote(inquiryProduct(current, item))">
                {{ t('product.requestQuote') }}
              </UButton>
              <p class="mt-3 text-sm text-muted">
                {{ t('product.quoteHint') }}
                <a :href="telHref" class="font-medium text-ink underline underline-offset-2">{{ contacts.phone }}</a>
              </p>
            </div>

            <section v-if="specs.length" class="mt-8">
              <h2 class="text-lg font-semibold">{{ t('product.specs') }}</h2>
              <dl class="mt-3 divide-y divide-line border-y border-line">
                <div v-for="d in specs" :key="d.label" class="flex justify-between gap-4 py-2.5">
                  <dt class="text-muted">{{ d.label }}</dt>
                  <dd class="text-right font-medium">{{ d.value }}</dd>
                </div>
              </dl>
            </section>
          </div>
        </div>

        <!-- Documents -->
        <section class="mt-14 rounded-lg bg-subtle p-6">
          <h2 class="text-xl font-semibold">{{ t('product.documents') }}</h2>
          <p class="mt-2 text-muted">{{ t('product.documentsLead') }}</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <UButton :to="assets.catalogPdf" external target="_blank" color="neutral" icon="i-lucide-file-down">{{ t('product.catalogPdf') }}</UButton>
            <UButton to="/o-sistemu" color="neutral" variant="outline" icon="i-lucide-info">{{ t('product.aboutSystem') }}</UButton>
          </div>
        </section>
      </div>
      <OrderSection />
    </main>
    <SiteFooter />
    <ImageLightbox v-model:index="lightbox" :images="lightboxImages" plain />
  </div>
</template>
