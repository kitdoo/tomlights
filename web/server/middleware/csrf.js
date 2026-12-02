// CSRF guard for admin mutations and the public order inquiry form. The session
// cookie is SameSite=Strict, so for admin this is defense in depth: reject
// cross-site POST/PATCH/PUT/DELETE to /api/admin/** and /api/inquiry whose
// Sec-Fetch-Site (or Origin) does not match this host. For the inquiry it
// keeps other sites from posting the form (mail spam).
const SAFE_METHODS = new Set(['GET', 'HEAD', 'OPTIONS'])

function reject(message) {
  throw createError({ statusCode: 403, data: { error: { code: 'PERMISSION_DENIED', message } } })
}

export default defineEventHandler((event) => {
  const path = event.path.split('?')[0]
  if (!path.startsWith('/api/admin/') && path !== '/api/inquiry') return
  if (SAFE_METHODS.has(event.method)) return

  const secFetchSite = getHeader(event, 'sec-fetch-site')
  if (secFetchSite) {
    if (secFetchSite === 'same-origin' || secFetchSite === 'none') return
    reject('Cross-site request rejected')
  }
  const origin = getHeader(event, 'origin')
  if (!origin) return
  let originHost
  try {
    originHost = new URL(origin).host
  } catch {
    reject('Invalid Origin header')
  }
  if (originHost !== getHeader(event, 'host')) reject('Cross-origin request rejected')
})
