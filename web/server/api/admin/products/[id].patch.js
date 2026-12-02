// PATCH /api/admin/products/:id { fields, mask: [paths], etag }
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const body = await jsonBody(event)
  const mask = Array.isArray(body.mask) ? body.mask.filter((p) => typeof p === 'string') : []
  const res = await adminCall(event, productsClient(), 'Update', {
    id,
    ...productFields(body.fields),
    options: { updateMask: { paths: mask }, etag: body.etag || undefined },
  })
  return res.product
})
