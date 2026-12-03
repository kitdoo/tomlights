import { Readable } from 'node:stream'

const FORWARD_RESPONSE = ['content-type', 'content-length', 'content-disposition', 'cache-control']

/**
 * Streams a file the backend builds for the admin (GET <backendHttpUrl>
 * <path>?<query>, with the session token) to the browser as a download.
 * The backend HTTP server is not exposed, hence the proxy.
 */
export async function proxyAdminFile(event, path, query = {}) {
  const token = requireAdminToken(event)
  const params = new URLSearchParams(Object.entries(query).filter(([, v]) => v !== undefined && v !== ''))
  const url = `${useRuntimeConfig().backendHttpUrl}${path}${params.size ? `?${params}` : ''}`
  const res = await fetch(url, { headers: { authorization: `Bearer ${token}` } }).catch(() => null)
  if (!res || !res.ok || !res.body) {
    const status = res?.status || 502
    if (status === 401) clearAdminToken(event)
    throw createError({
      statusCode: status,
      data: { error: { code: status === 401 ? 'UNAUTHENTICATED' : 'INTERNAL', message: 'File generation failed' } },
    })
  }
  for (const h of FORWARD_RESPONSE) {
    const v = res.headers.get(h)
    if (v) setResponseHeader(event, h, v)
  }
  return sendStream(event, Readable.fromWeb(res.body))
}
