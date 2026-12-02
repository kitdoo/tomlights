// PATCH /api/admin/orders/:id { fields, mask: [paths], etag }
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const body = await jsonBody(event)
  const mask = Array.isArray(body.mask) ? body.mask.filter((p) => typeof p === 'string') : []
  const res = await adminCall(event, ordersClient(), 'Update', {
    id,
    ...orderFields(body.fields),
    options: { updateMask: { paths: mask }, etag: body.etag || undefined },
  })
  return withItemImages(event, res.order)
})
