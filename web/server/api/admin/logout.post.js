// POST /api/admin/logout — tokens are stateless; dropping the cookie ends the session.
export default defineEventHandler((event) => {
  clearAdminToken(event)
  return { ok: true }
})
