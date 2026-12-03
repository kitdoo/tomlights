// GET /api/products/:slug — one catalog family for its product page
// (/proizvodi/:slug). The slug may be the family head's or any variant's;
// variantId says which member it named; related, the catalog categories that
// complete the system. Same public shape as /api/products.
const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

// Catalog categories that complete a 48 V system, by product type ("Za
// kompletan sistem" under the product page): a light needs a track, the
// track's power and connectors, and the control blocks; a track needs lights
// and its accessories; an accessory needs the track and lights; a control
// block, the lights it drives. Categories only, never particular products.
const LIGHTS = 'PRODUCT_CATEGORY_LIGHTS'
const TRACKS = 'PRODUCT_CATEGORY_TRACKS'
const CONTROL = 'PRODUCT_CATEGORY_CONTROL'
const OTHER = 'PRODUCT_CATEGORY_OTHER'
const RELATED_BY_TYPE = {
  PRODUCT_TYPE_LIGHT_SPOT: [TRACKS, OTHER, CONTROL],
  PRODUCT_TYPE_LIGHT_LINEAR: [TRACKS, OTHER, CONTROL],
  PRODUCT_TYPE_LIGHT_GRID: [TRACKS, OTHER, CONTROL],
  PRODUCT_TYPE_LIGHT_PENDANT: [TRACKS, OTHER, CONTROL],
  PRODUCT_TYPE_TRACK: [LIGHTS, OTHER],
  PRODUCT_TYPE_CONNECTOR: [TRACKS, LIGHTS],
  PRODUCT_TYPE_POWER: [TRACKS, LIGHTS],
  PRODUCT_TYPE_ACCESSORY: [TRACKS, LIGHTS],
  PRODUCT_TYPE_CONTROL: [LIGHTS],
}

/** Related categories for a 48 V product; none for other systems (downlights). */
function relatedFor(item) {
  if (item.system !== 'PRODUCT_SYSTEM_MAG48') return []
  return RELATED_BY_TYPE[item.type] || []
}

export default defineEventHandler(async (event) => {
  const slug = getRouterParam(event, 'slug')
  if (!slug || slug.length > 200 || !SLUG.test(slug)) {
    throw createError({ statusCode: 404, statusMessage: 'Product not found' })
  }
  let items
  try {
    items = await listAllCatalogItems()
  } catch (err) {
    throw mapGrpcError(err)
  }
  for (const item of items) {
    const member = item.slug === slug ? item : item.variants?.find((v) => v.slug === slug)
    if (member) return { item, variantId: member.id, related: relatedFor(item) }
  }
  throw createError({ statusCode: 404, statusMessage: 'Product not found' })
})
