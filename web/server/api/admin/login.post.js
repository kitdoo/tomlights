// POST /api/admin/login { username, password } — sets the httpOnly session cookie.
export default defineEventHandler(async (event) => {
  const body = await jsonBody(event)
  const username = typeof body.username === 'string' ? body.username : ''
  const password = typeof body.password === 'string' ? body.password : ''
  if (!username || !password) {
    throw createError({ statusCode: 400, data: { error: { code: 'INVALID_ARGUMENT', message: 'username and password are required' } } })
  }

  let res
  try {
    res = await grpcCall(authClient(), 'Login', { username, password }, { clientIp: clientIp(event) || 'unknown' })
  } catch (err) {
    throw mapGrpcError(err)
  }
  setAdminToken(event, res.token, res.expiresAt)
  return { ok: true, expiresAt: Number(res.expiresAt) }
})
