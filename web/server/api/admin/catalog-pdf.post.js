// POST /api/admin/catalog-pdf — generates the catalog PDF again on the
// backend (HTTP, with the session token) and returns
// { generatedAt, pages, size, fileName }.
export default defineEventHandler(async (event) => {
  const token = requireAdminToken(event)
  const config = useRuntimeConfig()
  try {
    return await $fetch(`${config.backendHttpUrl}/v1/admin/catalog-pdf`, {
      method: 'POST',
      headers: { authorization: `Bearer ${token}` },
    }).then((res) => res?.data || res)
  } catch (err) {
    const status = err?.response?.status || 502
    if (status === 401) clearAdminToken(event)
    throw createError({
      statusCode: status,
      data: { error: { code: status === 401 ? 'UNAUTHENTICATED' : 'INTERNAL', message: 'Catalog PDF generation failed' } },
    })
  }
})
