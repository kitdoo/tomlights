// DELETE /api/admin/orders/:id?etag=
export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const { etag } = getQuery(event)
  await adminCall(event, ordersClient(), 'Delete', { id, options: { etag: etag || undefined } })
  return { ok: true }
})
