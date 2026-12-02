// Request-body cap for /api/** mutations, checked from Content-Length before
// any route reads the body (h3's readBody / readMultipartFormData buffer the
// whole body in memory with no limit of their own). Node's HTTP parser never
// delivers more body than Content-Length, so the header check is a real cap.
// Bodies without a length (chunked) are refused: browsers always send one.
const SAFE_METHODS = new Set(['GET', 'HEAD', 'OPTIONS'])
const JSON_LIMIT = 1 << 20 // 1 MiB — products/orders are small JSON
const MULTIPART_OVERHEAD = 1 << 20 // boundaries + part headers

function fail(statusCode, code, message) {
  throw createError({ statusCode, data: { error: { code, message } } })
}

export default defineEventHandler((event) => {
  const path = event.path.split('?')[0]
  if (!path.startsWith('/api/') || SAFE_METHODS.has(event.method)) return

  const limit = path === '/api/admin/uploads'
    ? (Number(useRuntimeConfig().uploadMaxBytes) || 5 << 20) + MULTIPART_OVERHEAD
    : JSON_LIMIT

  const raw = getHeader(event, 'content-length')
  if (raw === undefined) {
    if (getHeader(event, 'transfer-encoding')) fail(411, 'LENGTH_REQUIRED', 'Content-Length required')
    return // no body at all (e.g. DELETE)
  }
  const length = Number(raw)
  if (!Number.isSafeInteger(length) || length < 0) fail(400, 'INVALID_ARGUMENT', 'Invalid Content-Length')
  if (length > limit) fail(413, 'FILE_TOO_LARGE', 'Request body too large')
})
