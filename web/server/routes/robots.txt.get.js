// GET /robots.txt — everything public is open to search engines and AI
// crawlers (GPTBot, OAI-SearchBot, ClaudeBot, PerplexityBot, Google-Extended,
// ... all fall under "*"). Closed: the admin app, the JSON API and the print
// pages (those also send X-Robots-Tag: noindex). /_nuxt/ and /uploads/ stay
// open: crawlers need the assets to render the page and index the photos.
export default defineEventHandler((event) => {
  const origin = siteOrigin(event)
  setResponseHeaders(event, {
    'content-type': 'text/plain; charset=utf-8',
    'cache-control': 'public, max-age=86400',
  })
  return [
    'User-agent: *',
    'Allow: /',
    'Disallow: /admin',
    'Disallow: /api/',
    'Disallow: /print/',
    '',
    `Sitemap: ${origin}/sitemap.xml`,
    '',
  ].join('\n')
})
