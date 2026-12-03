#!/usr/bin/env node
// Pre-scales the site's static photos (public/images) to WebP once, so the
// server never re-encodes them per visitor: <name>.jpg → <name>-<w>.webp next
// to it, for each width in app/config/site.js STATIC_IMAGE_WIDTHS. Run after
// replacing or adding a photo (npm run images) and commit the results; pages
// use them through staticSrc/staticSrcset (composables/staticImage.js).
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import sharp from 'sharp'
import { STATIC_IMAGE_WIDTHS } from '../app/config/site.js'

const publicDir = join(dirname(fileURLToPath(import.meta.url)), '..', 'public')

for (const [src, widths] of Object.entries(STATIC_IMAGE_WIDTHS)) {
  const input = readFileSync(join(publicDir, src))
  for (const w of widths) {
    const out = join(publicDir, src.replace(/\.(jpe?g|png)$/, `-${w}.webp`))
    const info = await sharp(input).rotate().resize({ width: w, withoutEnlargement: true }).webp({ quality: 80, effort: 6 }).toFile(out)
    console.log(`${out.slice(publicDir.length)}  ${info.width}×${info.height}  ${Math.round(info.size / 1024)} KB`)
  }
}
