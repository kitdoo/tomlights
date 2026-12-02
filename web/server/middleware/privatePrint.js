// Partner documents — the partner programme (/print/partneri) and the price
// list with partner prices (/print/cenovnik) — are sent to partners by hand,
// never published. The production server answers 404; they are saved as PDF
// from the dev server (npm run dev, then npm run pdf).
const PRIVATE_PAGES = new Set(['/print/partneri', '/print/cenovnik'])

export default defineEventHandler((event) => {
  if (import.meta.dev) return
  const path = getRequestURL(event).pathname.replace(/\/+$/, '')
  if (PRIVATE_PAGES.has(path)) {
    throw createError({ statusCode: 404, statusMessage: 'Not found' })
  }
})
