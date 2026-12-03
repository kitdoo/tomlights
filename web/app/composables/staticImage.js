// The site's static photos (public/images) as pre-scaled WebP files, made
// once by `npm run images` (scripts/static-images.mjs): the server only
// serves files, it never re-encodes a photo per visitor.

/** URL of the WebP copy of a static photo at width px. */
export function staticSrc(src, width) {
  return src.replace(/\.(jpe?g|png)$/, `-${width}.webp`)
}

/** srcset of a static photo over widths. */
export function staticSrcset(src, widths) {
  return widths.map((w) => `${staticSrc(src, w)} ${w}w`).join(', ')
}
