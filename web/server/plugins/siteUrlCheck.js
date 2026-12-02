// Canonical links, Open Graph, JSON-LD, the sitemap and llms.txt all build
// absolute URLs from NUXT_PUBLIC_SITE_URL. Without it (or with a localhost
// value left over from docker-compose's default) search engines index
// http://localhost/... — so say it loudly at startup in production.
export default defineNitroPlugin(() => {
  if (process.env.NODE_ENV !== 'production') return
  const siteUrl = String(useRuntimeConfig().public.siteUrl || '')
  let host = ''
  try {
    host = new URL(siteUrl).hostname
  } catch {
    // empty or not a URL
  }
  if (!host || host === 'localhost' || host === '127.0.0.1' || host === '::1') {
    console.warn(`[seo] NUXT_PUBLIC_SITE_URL is "${siteUrl}": canonical, Open Graph, sitemap and llms.txt URLs will be wrong. Set it to the public origin, e.g. https://example.com (SITE_URL in the root .env for docker compose).`)
  }
})
