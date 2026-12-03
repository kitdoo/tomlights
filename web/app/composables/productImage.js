// Product photos at the size they are shown: /img/:w/:file serves an
// uploaded photo (/uploads/:file) scaled down as WebP (server/routes/img).
// Other paths (the placeholder, static images) are returned as they are.
const UPLOADS = '/uploads/'
const SRCSET_WIDTHS = [400, 800, 1200]

const uploaded = (path) => typeof path === 'string' && path.startsWith(UPLOADS)

/** URL of the photo scaled to width px (160, 400, 800 or 1200). */
export function imageSrc(path, width) {
  return uploaded(path) ? `/img/${width}/${path.slice(UPLOADS.length)}` : path
}

/** srcset for a photo shown large; undefined for non-uploaded paths. */
export function imageSrcset(path) {
  if (!uploaded(path)) return undefined
  return SRCSET_WIDTHS.map((w) => `${imageSrc(path, w)} ${w}w`).join(', ')
}
