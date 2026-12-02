// Client IP for rate limiting (login). X-Forwarded-For is client-controlled:
// its left-most entry is whatever the caller wrote, so it is never trusted
// as-is. Each trusted reverse proxy in front of Nuxt appends the address it
// saw, so with N trusted hops (NUXT_TRUSTED_PROXY_HOPS) the real client is
// N entries from the right of [...x-forwarded-for, socket peer].
// With 0 hops (Nuxt reached directly) only the socket peer counts.

/** @param {import('h3').H3Event} event */
export function clientIp(event) {
  const peer = event.node.req.socket?.remoteAddress || ''
  const hops = Math.max(0, Math.floor(Number(useRuntimeConfig().trustedProxyHops) || 0))
  if (hops === 0) return peer

  const chain = String(getHeader(event, 'x-forwarded-for') || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  chain.push(peer)
  return chain[Math.max(0, chain.length - 1 - hops)] || peer
}
