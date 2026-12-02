// GET /katalog.pdf — the catalog with prices, made and stored by the backend
// (internal/pkg/catalogpdf; regenerated from the admin, or by itself when
// missing or from an earlier month). Proxied like /uploads/**: the backend
// HTTP server is not exposed.
import { Readable } from 'node:stream'

const FORWARD_REQUEST = ['if-none-match', 'if-modified-since', 'range']
const FORWARD_RESPONSE = ['content-type', 'content-length', 'content-disposition', 'cache-control', 'last-modified', 'etag', 'accept-ranges', 'content-range']

export default defineEventHandler(async (event) => {
  const headers = {}
  for (const h of FORWARD_REQUEST) {
    const v = getHeader(event, h)
    if (v) headers[h] = v
  }
  const res = await fetch(`${useRuntimeConfig().backendHttpUrl}/catalog/katalog.pdf`, { headers }).catch(() => null)
  if (!res || (res.status >= 400) || (!res.body && res.status !== 304)) {
    throw createError({ statusCode: 503, statusMessage: 'Catalog PDF unavailable' })
  }
  setResponseStatus(event, res.status)
  for (const h of FORWARD_RESPONSE) {
    const v = res.headers.get(h)
    if (v) setResponseHeader(event, h, v)
  }
  return res.status === 304 ? null : sendStream(event, Readable.fromWeb(res.body))
})
