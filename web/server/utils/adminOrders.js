const STATUSES = new Set(['ORDER_STATUS_CREATED', 'ORDER_STATUS_FINISHED'])

/** OrdersService.List filter from query params (from/to are unix seconds). */
export function orderListFilter(q) {
  const filter = {}
  if (typeof q.status === 'string' && STATUSES.has(q.status)) filter.statuses = [q.status]
  if (typeof q.q === 'string' && q.q.trim()) filter.searchQuery = q.q.trim()
  const from = Number(q.from)
  const to = Number(q.to)
  if (from || to) filter.orderedAt = { ...(from ? { from } : {}), ...(to ? { to } : {}) }
  return filter
}

export const orderListSort = { field: 'FIELD_ORDERED_AT', direction: 'SORT_DIRECTION_DESC' }

/** Fields the admin form may send on create/update. */
export function orderFields(fields = {}) {
  const out = {}
  if (fields.orderedAt) out.orderedAt = Number(fields.orderedAt)
  if (fields.customer !== undefined) out.customer = String(fields.customer)
  if (fields.note !== undefined) out.note = String(fields.note)
  if (STATUSES.has(fields.status)) out.status = fields.status
  if (Array.isArray(fields.items)) {
    out.items = fields.items.map((it) => ({
      productId: String(it.productId || ''),
      quantity: Number(it.quantity) || 0,
      ...(it.unitPriceAmount !== undefined && it.unitPriceAmount !== null && it.unitPriceAmount !== ''
        ? { unitPriceAmount: Number(it.unitPriceAmount) }
        : {}),
    }))
  }
  return out
}

/**
 * Adds productImage (first image path, or '') to each order line so the admin
 * can recognise products at a glance, with one ProductsService.GetBatch call.
 * Order lines only snapshot the name; a product that is gone just gets no
 * image, and a failed lookup leaves the order without images.
 */
export async function withItemImages(event, order) {
  if (!order?.items?.length) return order
  const ids = [...new Set(order.items.map((it) => it.productId))]
  let images = new Map()
  try {
    const res = await adminCall(event, productsClient(), 'GetBatch', { ids })
    images = new Map((res.items || []).map((p) => [p.id, p.images?.[0]?.path || '']))
  } catch (err) {
    if (err?.statusCode === 401) throw err
  }
  return { ...order, items: order.items.map((it) => ({ ...it, productImage: images.get(it.productId) || '' })) }
}
