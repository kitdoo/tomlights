// GET /api/admin/orders.xlsx?from=&to=&status=&q=&name= — the filtered
// sales log as an Excel workbook, built by the backend.
export default defineEventHandler((event) => {
  const q = getQuery(event)
  const pick = (k) => (typeof q[k] === 'string' ? q[k] : undefined)
  return proxyAdminFile(event, '/v1/admin/reports/orders.xlsx', {
    from: pick('from'), to: pick('to'), status: pick('status'), q: pick('q'), name: pick('name'),
  })
})
