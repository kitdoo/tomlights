// The admin bearer token lives only in an httpOnly cookie: the browser can
// never read it, and server routes forward it to the backend as
// "authorization: Bearer <token>". The backend verifies it on every call.
export const ADMIN_COOKIE = 'tl_admin'

/**
 * @param {import('h3').H3Event} event
 * @param {string} token
 * @param {number} expiresAt unix seconds
 */
export function setAdminToken(event, token, expiresAt) {
  const config = useRuntimeConfig()
  const maxAge = Math.max(0, Number(expiresAt) - Math.floor(Date.now() / 1000))
  setCookie(event, ADMIN_COOKIE, token, {
    httpOnly: true,
    secure: config.cookieSecure !== false && config.cookieSecure !== 'false',
    sameSite: 'strict',
    path: '/',
    maxAge,
  })
}

export function clearAdminToken(event) {
  deleteCookie(event, ADMIN_COOKIE, { path: '/' })
}

export function getAdminToken(event) {
  return getCookie(event, ADMIN_COOKIE) || ''
}

/** Throws 401 when no admin cookie is present. */
export function requireAdminToken(event) {
  const token = getAdminToken(event)
  if (!token) {
    throw createError({
      statusCode: 401,
      data: { error: { code: 'UNAUTHENTICATED', message: 'Session expired or missing' } },
    })
  }
  return token
}

/**
 * Calls an admin gRPC method with the session token. An UNAUTHENTICATED
 * answer (expired or rotated secret) also clears the stale cookie.
 */
export async function adminCall(event, client, method, request) {
  const token = requireAdminToken(event)
  try {
    return await grpcCall(client, method, request, { token })
  } catch (err) {
    const mapped = mapGrpcError(err)
    if (mapped.statusCode === 401) clearAdminToken(event)
    throw mapped
  }
}
