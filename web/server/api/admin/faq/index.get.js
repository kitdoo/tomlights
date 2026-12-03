// GET /api/admin/faq?q= — every question in display order;
// q keeps the questions containing all of its words.
const LIMIT = 500

export default defineEventHandler(async (event) => {
  const q = getQuery(event)
  const filter = {}
  if (typeof q.q === 'string' && q.q.trim()) filter.searchQuery = q.q.trim().slice(0, 200)
  const res = await adminCall(event, faqClient(), 'List', {
    sort: { field: 'FIELD_SORT_POSITION', direction: 'SORT_DIRECTION_ASC' },
    pagination: { limit: LIMIT },
    filter,
    options: { includeTotalCount: true },
  })
  return { items: res.items || [], total: Number(res.total || 0) }
})
