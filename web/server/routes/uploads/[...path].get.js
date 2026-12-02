// GET /uploads/** — product images, proxied from the backend HTTP server
// (which is not exposed outside the compose network).
import { Readable } from 'node:stream'

const FILE = /^[0-9a-f-]{36}\.(jpg|png|webp)$/

export default defineEventHandler(async (event) => {
  const file = getRouterParam(event, 'path') || ''
  if (!FILE.test(file)) {
    throw createError({ statusCode: 404 })
  }
  const config = useRuntimeConfig()
  const res = await fetch(`${config.backendHttpUrl}/uploads/${file}`).catch(() => null)
  if (!res || !res.ok || !res.body) {
    throw createError({ statusCode: res?.status === 404 ? 404 : 502 })
  }
  for (const header of ['content-type', 'content-length', 'cache-control', 'last-modified', 'etag']) {
    const value = res.headers.get(header)
    if (value) setResponseHeader(event, header, value)
  }
  return sendStream(event, Readable.fromWeb(res.body))
})
