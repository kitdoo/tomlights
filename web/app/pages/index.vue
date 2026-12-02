<script setup>
import { assets, contacts } from '~/config/site.js'

const { t } = useI18n()
const config = useRuntimeConfig()
const requestURL = useRequestURL()
const siteUrl = computed(() => config.public.siteUrl || requestURL.origin)
const absolute = (path) => new URL(path, siteUrl.value).toString()

const { data: catalog } = await useFetch('/api/products', { key: 'catalog-initial', default: () => ({ items: [], nextCursor: '' }) })

// Structured data lists every variant as its own product ("Spot S · 20 W").
const ldProducts = computed(() => (catalog.value?.items || []).flatMap((item) => {
  if (!item.variants?.length) return [item]
  return item.variants.map((v) => {
    const values = (item.variantAxes || []).map((axis) => v.details?.find((d) => d.label === axis)?.value).filter(Boolean)
    return { ...v, name: [v.name, ...values].join(' · ') }
  })
}))

useSeoMeta({
  title: t('meta.title'),
  description: t('meta.description'),
  ogTitle: t('meta.title'),
  ogDescription: t('meta.description'),
  ogType: 'website',
  ogLocale: 'sr_RS',
  ogImage: () => absolute(assets.hero),
  twitterCard: 'summary_large_image',
})

useHead({
  link: [{ rel: 'canonical', href: () => absolute('/') }],
  script: [{
    type: 'application/ld+json',
    innerHTML: () => JSON.stringify({
      '@context': 'https://schema.org',
      '@graph': [
        {
          '@type': 'Store',
          name: contacts.brand,
          legalName: contacts.company,
          url: absolute('/'),
          image: absolute(assets.hero),
          email: contacts.email,
          telephone: contacts.phone.replace(/\s+/g, ''),
          address: { '@type': 'PostalAddress', streetAddress: contacts.street, addressLocality: contacts.city, addressCountry: 'RS' },
          sameAs: [contacts.instagramUrl],
        },
        ...ldProducts.value.map((p) => ({
          '@type': 'Product',
          name: p.name,
          url: absolute(`/proizvodi/${p.slug}`),
          description: p.shortDescription || undefined,
          sku: p.sku || undefined,
          image: (p.images || []).map((img) => absolute(img.path)),
          brand: { '@type': 'Brand', name: contacts.brand },
          ...(p.priceAmount && !p.priceOnRequest
            ? { offers: { '@type': 'Offer', priceCurrency: 'RSD', price: (Number(p.priceAmount) / 100).toFixed(2), availability: 'https://schema.org/InStock', url: absolute(`/proizvodi/${p.slug}`) } }
            : {}),
        })),
      ],
    }),
  }],
})
</script>

<template>
  <div>
    <StickyBar />
    <main>
      <HeroSection />
      <SistemSection />
      <AdvantagesSection />
      <KatalogSection :initial="catalog" />
      <OrderSection />
    </main>
    <SiteFooter />
  </div>
</template>
