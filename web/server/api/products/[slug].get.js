// GET /api/products/:slug — one catalog family for its product page
// (/proizvodi/:slug). The slug may be the family head's or any variant's;
// variantId says which member it named. Same public shape as /api/products.
const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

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
    if (member) return { item, variantId: member.id }
  }
  throw createError({ statusCode: 404, statusMessage: 'Product not found' })
})
