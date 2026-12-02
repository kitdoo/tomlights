// POST /api/admin/products/:id/prices { kind, priceAmount?, discountPercentage?, startsAt?, endsAt? }
const KINDS = new Set(['PRICE_KIND_REGULAR', 'PRICE_KIND_DISCOUNT'])

export default defineEventHandler(async (event) => {
  const productId = uuidParam(event, 'id')
  const body = await jsonBody(event)
  const req = { productId, kind: KINDS.has(body.kind) ? body.kind : 'PRICE_KIND_UNSPECIFIED' }
  for (const key of ['priceAmount', 'discountPercentage', 'startsAt', 'endsAt']) {
    if (body[key] !== undefined && body[key] !== null && body[key] !== '') req[key] = Number(body[key])
  }
  const res = await adminCall(event, pricesClient(), 'Create', req)
  return res.priceRecord
})
