// GET /api/admin/products?category=&published=&q=&familyId=&cursor=&limit=&withPrices=1
export default defineEventHandler(async (event) => {
  const q = getQuery(event)
  const filter = {}
  if (typeof q.category === 'string' && q.category) filter.categories = [q.category]
  if (q.published === 'true' || q.published === 'false') filter.published = q.published === 'true'
  if (typeof q.q === 'string' && q.q.trim()) filter.searchQuery = q.q.trim()
  if (typeof q.familyId === 'string' && /^[0-9a-f-]{36}$/i.test(q.familyId)) filter.familyIds = [q.familyId]

  const res = await adminCall(event, productsClient(), 'List', {
    sort: { field: 'FIELD_SORT_POSITION', direction: 'SORT_DIRECTION_ASC' },
    pagination: { limit: Math.min(Number(q.limit) || 50, 200), cursor: q.cursor || undefined },
    filter,
    options: { includeTotalCount: true },
  })
  let items = res.items || []
  if (q.withPrices === '1') {
    const prices = await currentPrices(event, items.map((p) => p.id))
    items = items.map((p) => ({ ...p, ...prices.get(p.id) }))
  }
  return { items, total: Number(res.total || 0), nextCursor: res.nextCursor || '' }
})
