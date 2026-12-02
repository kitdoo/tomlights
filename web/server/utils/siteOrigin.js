// Public origin for absolute URLs in robots.txt, sitemap.xml and llms.txt:
// NUXT_PUBLIC_SITE_URL, else the request's own origin (fine in dev; behind a
// proxy or on a cached SWR render the request origin can be wrong, which is
// why production must set the variable — see plugins/siteUrlCheck.js).
export function siteOrigin(event) {
  const configured = String(useRuntimeConfig(event).public.siteUrl || '').replace(/\/+$/, '')
  return configured || getRequestURL(event).origin
}

/** Escapes text for XML element content and attribute values. */
export function xmlEscape(value) {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;')
}
