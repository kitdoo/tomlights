// GET /api/admin/orders/:id
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const res = await adminCall(event, ordersClient(), 'Get', { id })
  return withItemImages(event, res.order)
})
