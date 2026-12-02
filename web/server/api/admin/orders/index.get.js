// GET /api/admin/orders?from=&to=&status=&q=&cursor=
export default defineEventHandler(async (event) => {
  const q = getQuery(event)
  const res = await adminCall(event, ordersClient(), 'List', {
    sort: orderListSort,
    pagination: { limit: 50, cursor: q.cursor || undefined },
    filter: orderListFilter(q),
    options: { includeTotalCount: true },
  })
  return {
    items: res.items || [],
    total: Number(res.total || 0),
    nextCursor: res.nextCursor || '',
    sumTotalAmount: res.sumTotalAmount || '0',
  }
})
