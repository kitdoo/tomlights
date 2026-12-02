// POST /api/admin/products { fields }
export default defineEventHandler(async (event) => {
  const body = await jsonBody(event)
  const res = await adminCall(event, productsClient(), 'Create', productFields(body.fields))
  return res.product
})
