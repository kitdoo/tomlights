// GET /api/products?category=&cursor= — public catalog, 6 per page.
const CATEGORIES = new Set(['PRODUCT_CATEGORY_LIGHTS', 'PRODUCT_CATEGORY_TRACKS', 'PRODUCT_CATEGORY_CONTROL', 'PRODUCT_CATEGORY_MORE', 'PRODUCT_CATEGORY_OTHER'])
const PAGE_SIZE = 6

export default defineEventHandler(async (event) => {
  const query = getQuery(event)
  const category = typeof query.category === 'string' && CATEGORIES.has(query.category) ? query.category : undefined
  const cursor = typeof query.cursor === 'string' && query.cursor ? query.cursor : undefined

  try {
    const res = await grpcCall(catalogClient(), 'List', {
      pagination: { limit: PAGE_SIZE, cursor },
      filter: { categories: category ? [category] : [] },
    })
    return { items: (res.items || []).map(toPublicCatalogItem), nextCursor: res.nextCursor || '' }
  } catch (err) {
    throw mapGrpcError(err)
  }
})
