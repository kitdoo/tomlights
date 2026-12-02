// GET /sitemap.xml — the public pages, the PDF catalog and a page per
// product family (/proizvodi/:slug, the head's slug — variant URLs are
// canonicalised to it). The landing page carries the hero and system photos;
// each product page its family's photos. If the catalog is unreachable the
// sitemap still lists the static pages.
import { assets } from '~/config/site.js'

const PAGES = ['/', '/o-sistemu', '/politika-privatnosti', assets.catalogPdf]

async function productPages() {
  try {
    const items = await listAllCatalogItems()
    return items.map((item) => ({
      path: `/proizvodi/${item.slug}`,
      images: [item, ...(item.variants || [])].flatMap((p) => (p.images || []).map((img) => img.path)),
    }))
  } catch (err) {
    console.error('[sitemap.xml] catalog unavailable:', err.message)
    return []
  }
}

export default defineEventHandler(async (event) => {
  const origin = siteOrigin(event)
  const abs = (path) => xmlEscape(new URL(path, origin).toString())

  const imageTags = (paths) => [...new Set(paths)]
    .map((path) => `\n    <image:image><image:loc>${abs(path)}</image:loc></image:image>`).join('')
  const url = (path, images = []) => `  <url>\n    <loc>${abs(path)}</loc>${imageTags(images)}\n  </url>`

  const landingImages = [assets.hero, ...assets.systemImages.map((img) => img.src)]
  const urls = [
    ...PAGES.map((path) => url(path, path === '/' ? landingImages : [])),
    ...(await productPages()).map((p) => url(p.path, p.images)),
  ]

  setResponseHeaders(event, {
    'content-type': 'application/xml; charset=utf-8',
    'cache-control': 'public, max-age=3600',
  })
  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
${urls.join('\n')}
</urlset>
`
})
