/**
 * Single place for business contacts and static asset paths used on the
 * landing page.
 */
export const contacts = {
  company: 'Tom Studio 021 doo',
  brand: 'TOM lights',
  // Street and city separately for the JSON-LD PostalAddress (pages/index.vue).
  street: 'Veselina Masleše 56',
  city: 'Novi Sad',
  address: 'Veselina Masleše 56, Novi Sad',
  mapsUrl: 'https://www.google.com/maps/search/?api=1&query=Veselina+Masle%C5%A1e+56%2C+Novi+Sad%2C+Srbija',
  email: 'info@tom.archi',
  website: 'lights.tom.archi',
  phone: '+381 61 637 9019',
  instagramHandle: 'tomlights_rs',
  instagramUrl: 'https://www.instagram.com/tomlights_rs/',
}

export const telHref = `tel:${contacts.phone.replace(/\s+/g, '')}`

export const assets = {
  hero: '/images/hero.jpg',
  productPlaceholder: '/images/product-placeholder.jpg',
  // Landing grid order; pages that show one image pick it by n.
  systemImages: [1, 2, 4, 3].map((n) => ({ n, src: `/images/system/${n}.jpg` })),
  // Catalog of the current month with the price list as a PDF
  // (made by the backend in Go: internal/pkg/catalogpdf).
  catalogPdf: '/katalog.pdf',
}

// Pre-scaled WebP widths of the static photos (npm run images writes
// <name>-<w>.webp next to each; composables/staticImage.js uses them).
export const HERO_WIDTHS = [640, 1024, 1536, 2048, 2560]
export const SYSTEM_WIDTHS = [400, 800, 1200]
export const STATIC_IMAGE_WIDTHS = {
  [assets.hero.slice(1)]: HERO_WIDTHS,
  ...Object.fromEntries(assets.systemImages.map((img) => [img.src.slice(1), SYSTEM_WIDTHS])),
}
