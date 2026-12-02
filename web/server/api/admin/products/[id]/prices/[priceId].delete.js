// DELETE /api/admin/products/:id/prices/:priceId?etag= — cancel a not-yet-started record.
export default defineEventHandler(async (event) => {
  uuidParam(event, 'id')
  const id = uuidParam(event, 'priceId')
  const { etag } = getQuery(event)
  await adminCall(event, pricesClient(), 'Delete', { id, options: { etag: etag || undefined } })
  return { ok: true }
})
