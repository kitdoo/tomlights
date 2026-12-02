// GET /api/admin/products/:id?withPrice=1
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const res = await adminCall(event, productsClient(), 'Get', { id })
  if (getQuery(event).withPrice === '1') {
    return { ...res.product, ...(await currentPrices(event, [id])).get(id) }
  }
  return res.product
})
