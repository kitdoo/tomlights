// DELETE /api/admin/products/:id?etag=
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const { etag } = getQuery(event)
  await adminCall(event, productsClient(), 'Delete', { id, options: { etag: etag || undefined } })
  return { ok: true }
})
