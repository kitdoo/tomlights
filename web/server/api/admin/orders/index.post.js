// POST /api/admin/orders { fields }
export default defineEventHandler(async (event) => {
  const body = await jsonBody(event)
  const res = await adminCall(event, ordersClient(), 'Create', orderFields(body.fields))
  return withItemImages(event, res.order)
})
