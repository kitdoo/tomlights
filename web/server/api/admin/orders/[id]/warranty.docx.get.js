// GET /api/admin/orders/:id/warranty.docx — the order's warranty card
// (Word), built by the backend.
export default defineEventHandler((event) =>
  proxyAdminFile(event, '/v1/admin/reports/warranty.docx', { order: getRouterParam(event, 'id') }))
