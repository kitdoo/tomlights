// GET /img/:w/:file — a product photo (/uploads/:file) scaled down to w px
// wide and re-encoded as WebP, for the catalog, product pages and forms (see
// composables/productImage.js). The original stays untouched at /uploads/
// (lightbox, Open Graph, JSON-LD). Never enlarges; quality 82 looks the same
// as the JPEG at the shown size and weighs 70–85 % less.
//
// File names are content-unique UUIDs, so responses are cached forever by the
// browser, and here in memory (up to MAX_CACHE_BYTES, oldest out first) so a
// photo is encoded once per width, not on every visitor. One encode at a time:
// the server is a small shared VM.
import sharp from 'sharp'

const WIDTHS = new Set([160, 400, 800, 1200])
const FILE = /^[0-9a-f-]{36}\.(jpg|png|webp)$/
const MAX_CACHE_BYTES = 64 << 20

sharp.concurrency(1)

const cache = new Map() // "w/file" -> { job: Promise<Buffer>, size }
let cachedBytes = 0

function remember(key, job) {
  const entry = { job, size: 0 }
  cache.set(key, entry)
  job.then(
    (buf) => {
      entry.size = buf.length
      cachedBytes += buf.length
      for (const [k, e] of cache) {
        if (cachedBytes <= MAX_CACHE_BYTES) break
        cache.delete(k)
        cachedBytes -= e.size
      }
    },
    () => cache.delete(key),
  )
  return job
}

async function render(url, width) {
  const res = await fetch(url).catch(() => null)
  if (!res || !res.ok) {
    throw createError({ statusCode: res?.status === 404 ? 404 : 502 })
  }
  const input = Buffer.from(await res.arrayBuffer())
  return sharp(input)
    .rotate()
    .resize({ width, withoutEnlargement: true })
    .webp({ quality: 82, effort: 5 })
    .toBuffer()
}

export default defineEventHandler(async (event) => {
  const width = Number(getRouterParam(event, 'w'))
  const file = getRouterParam(event, 'file') || ''
  if (!WIDTHS.has(width) || !FILE.test(file)) {
    throw createError({ statusCode: 404 })
  }
  const key = `${width}/${file}`
  const job = cache.get(key)?.job
    || remember(key, render(`${useRuntimeConfig(event).backendHttpUrl}/uploads/${file}`, width))
  const body = await job
  setResponseHeaders(event, {
    'content-type': 'image/webp',
    'content-length': String(body.length),
    'cache-control': 'public, max-age=31536000, immutable',
  })
  return body
})
