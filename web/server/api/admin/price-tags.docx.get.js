// GET /api/admin/price-tags.docx — showroom price tags of every published
// product (Word), built by the backend.
export default defineEventHandler((event) => proxyAdminFile(event, '/v1/admin/reports/price-tags.docx'))
