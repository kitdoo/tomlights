// GET /api/admin/products/:id/prices?cursor= — history, newest start first.
export default defineEventHandler(async (event) => {
  const productId = uuidParam(event, 'id')
  const { cursor } = getQuery(event)
  const res = await adminCall(event, pricesClient(), 'List', {
    productId,
    sort: { field: 'FIELD_STARTS_AT', direction: 'SORT_DIRECTION_DESC' },
    pagination: { limit: 100, cursor: cursor || undefined },
  })
  return { items: res.items || [], nextCursor: res.nextCursor || '' }
})
