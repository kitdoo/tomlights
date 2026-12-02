// /admin/** pages redirect to /admin/login without a session cookie. The
// token itself is verified by the backend on every API call; a stale cookie
// is cleared there and the client bounces back to the login page.
export default defineEventHandler((event) => {
  const path = event.path.split('?')[0]
  if (!path.startsWith('/admin') || path.startsWith('/api/')) return
  if (path === '/admin/login' || path.startsWith('/admin/login/')) return
  if (path.startsWith('/admin/_') || path.includes('.')) return
  if (!getAdminToken(event)) {
    return sendRedirect(event, `/admin/login?redirect=${encodeURIComponent(event.path)}`, 302)
  }
})
