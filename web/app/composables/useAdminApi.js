/**
 * $fetch wrapper for /api/admin/**: a 401 sends the admin back to the login
 * page; other failures resolve to a user-facing message via errorMessage().
 */
export function useAdminApi() {
  const route = useRoute()

  async function api(url, opts = {}) {
    try {
      return await $fetch(url, opts)
    } catch (err) {
      if (err?.response?.status === 401 || err?.statusCode === 401) {
        await navigateTo({ path: '/admin/login', query: { redirect: route.fullPath } })
      }
      throw err
    }
  }

  /**
   * Downloads a file the backend generates (it can take seconds), so the
   * caller can show a spinner until it arrives; the browser then saves it
   * under the server's filename.
   */
  async function download(url, query) {
    let res
    try {
      res = await $fetch.raw(url, { query, responseType: 'blob' })
    } catch (err) {
      if (err?.response?.status === 401) {
        await navigateTo({ path: '/admin/login', query: { redirect: route.fullPath } })
      }
      throw err
    }
    const disposition = res.headers.get('content-disposition') || ''
    const name = /filename="?([^";]+)"?/.exec(disposition)?.[1] || url.split('/').pop()
    const href = URL.createObjectURL(res._data)
    const a = Object.assign(document.createElement('a'), { href, download: name })
    document.body.append(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(href), 1000)
  }

  return { api, download }
}

/** { code, message, field } from a BFF error response. */
function apiError(err) {
  return err?.data?.data?.error || err?.data?.error || { code: 'INTERNAL', message: err?.message || '' }
}

/** Maps BFF/backend errors to Serbian UI text. */
export function useErrorMessage() {
  const { t, te } = useI18n()
  const KNOWN = {
    'product slug conflict': 'admin.products.slugConflict',
    'product sku conflict': 'admin.products.skuConflict',
    'no regular price in effect at discount start': 'admin.prices.noRegularPrice',
    'discount overlaps an existing discount': 'admin.prices.overlap',
    'price record has already started': 'admin.prices.started',
    'price cannot start in the past': 'admin.prices.startsInPast',
    'stale entity': 'admin.common.stale',
  }
  return (err) => {
    const e = apiError(err)
    if (e.code === 'ABORTED') return t('admin.common.stale')
    if (e.code === 'FAILED_PRECONDITION' && String(e.message).startsWith('order item has no price')) return t('admin.orders.priceMissing')
    if (String(e.message).includes('invalid discount')) return t('admin.prices.invalidDiscount')
    const key = KNOWN[e.message]
    if (key) return t(key)
    // Backend messages are English: show a Serbian text per error kind.
    const kind = `admin.common.errors.${e.code}`
    return te(kind) ? t(kind) : t('admin.common.error')
  }
}
