// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',
  devtools: { enabled: true },

  app: {
    head: {
      htmlAttrs: { lang: 'sr-Latn' },
      link: [{ rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' }],
      script: [{
        // Runs before the page is parsed: the landing page always opens at the
        // hero, so drop any #hash (the browser would jump to it) and stop the
        // browser from restoring the last scroll position on reload.
        tagPosition: 'head',
        innerHTML: "if(location.pathname==='/'){history.scrollRestoration='manual';if(location.hash)history.replaceState(null,'','/'+location.search)}",
      }],
    },
  },

  // Node.js server runtime is required — @grpc/grpc-js needs net/http2,
  // not available on edge/serverless presets.
  nitro: {
    preset: 'node-server',
    routeRules: {
      // Security headers on every response (HSTS is set by the TLS proxy):
      // no framing (clickjacking on the admin), no MIME sniffing, no full
      // URLs leaked to other sites, no device APIs.
      '/**': {
        headers: {
          'x-frame-options': 'DENY',
          'x-content-type-options': 'nosniff',
          'referrer-policy': 'strict-origin-when-cross-origin',
          'permissions-policy': 'camera=(), microphone=(), geolocation=(), payment=()',
        },
      },
      // Landing page: SSR, served stale-while-revalidate for 5 minutes.
      '/': { swr: 300 },
      // Admin is a client-rendered app behind the session cookie.
      '/admin/**': { ssr: false, headers: { 'cache-control': 'no-store' } },
      // Built from the whole catalog (one gRPC sweep), so cached for an hour.
      '/sitemap.xml': { swr: 3600 },
      '/llms.txt': { swr: 3600 },
      '/images/**': { headers: { 'cache-control': 'public, max-age=2592000' } },
      // Printed documents (scripts/print-pdf.mjs): always fresh, not indexed.
      '/print/**': { headers: { 'cache-control': 'no-store', 'x-robots-tag': 'noindex, nofollow' } },
    },
  },

  modules: ['@nuxt/ui', '@nuxtjs/i18n', 'nuxt-gtag'],

  // Google Analytics 4. The ID is public.gtag.id, filled at container start
  // from NUXT_PUBLIC_GTAG_ID; an empty ID means no analytics and no consent
  // banner. `enabled` stays true: it is read once at build time, when the
  // Docker image has no ID yet. initMode 'manual': gtag.js loads only after
  // the visitor accepts in CookieConsent.vue (useAnalyticsConsent).
  gtag: {
    enabled: true,
    initMode: 'manual',
  },

  // The site and the admin are light only: without this, a visitor whose
  // system is in dark mode got Nuxt UI's dark surfaces (e.g. a black select
  // on hover) under the site's dark text.
  ui: { colorMode: false },

  css: ['~/assets/css/main.css'],

  components: [{ path: '~/components', pathPrefix: false }],

  i18n: {
    locales: [{ code: 'sr', language: 'sr-Latn-RS', file: 'sr.json' }],
    defaultLocale: 'sr',
    langDir: 'locales',
    strategy: 'no_prefix',
  },

  runtimeConfig: {
    // Private — server routes only (server/**), never reaches the browser
    // bundle. Overridable with NUXT_GRPC_BASE_URL, NUXT_BACKEND_HTTP_URL, ...
    grpc: {
      baseUrl: '',
      timeoutMs: 15000,
    },
    // Backend HTTP server: product images and the catalog PDF.
    backendHttpUrl: '',
    // Reverse proxies in front of Nuxt that append to X-Forwarded-For
    // (NUXT_TRUSTED_PROXY_HOPS). 0 = Nuxt is reached directly and the header
    // is ignored; 1 = one nginx/Caddy/Traefik in front. Used for the login
    // rate limit, so a wrong (too high) value lets clients spoof their IP.
    trustedProxyHops: 0,
    // Max size of one uploaded image (NUXT_UPLOAD_MAX_BYTES); keep equal to
    // the backend's APP__UPLOADS__MAX_SIZE_BYTES.
    uploadMaxBytes: 5242880,
    // Session cookie "Secure" flag; only turn off for plain-HTTP testing on
    // a non-localhost host (NUXT_COOKIE_SECURE=false).
    cookieSecure: true,
    public: {
      appName: 'TOM lights',
      // Absolute origin, no trailing slash, for Open Graph / JSON-LD URLs
      // (NUXT_PUBLIC_SITE_URL).
      siteUrl: '',
    },
  },
})
