// GET /api/catalog-all — every published family at once, for the printed
// catalog and price list (/print/*). Same public shape as /api/products.
export default defineEventHandler(async () => {
  try {
    return { items: await listAllCatalogItems() }
  } catch (err) {
    throw mapGrpcError(err)
  }
})
