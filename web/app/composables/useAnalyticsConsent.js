// Google Analytics 4 (nuxt-gtag, initMode 'manual'), loaded only after the
// visitor agrees in the consent banner (ZZPL: analytics cookies need
// consent). The choice is kept in localStorage. Without a GA ID
// (NUXT_PUBLIC_GTAG_ID) there is no analytics and no banner.
const STORAGE_KEY = 'tl-analytics-consent'

export function useAnalyticsConsent() {
  const enabled = Boolean(useRuntimeConfig().public.gtag.id)
  const { initialize } = useGtag()
  // null until read on the client, then 'granted' | 'denied' | '' (not asked).
  const choice = useState('analytics-consent', () => null)

  function init() {
    if (!enabled || choice.value !== null) return
    choice.value = localStorage.getItem(STORAGE_KEY) || ''
    if (choice.value === 'granted') initialize()
  }

  function accept() {
    localStorage.setItem(STORAGE_KEY, 'granted')
    choice.value = 'granted'
    initialize()
  }

  function decline() {
    localStorage.setItem(STORAGE_KEY, 'denied')
    choice.value = 'denied'
  }

  // "Povuci saglasnost" on the privacy page: forget the choice and ask again.
  // If analytics was running, delete its cookies and reload so the loaded
  // gtag.js is gone.
  function reset() {
    localStorage.removeItem(STORAGE_KEY)
    if (choice.value === 'granted') {
      clearGaCookies()
      location.reload()
      return
    }
    choice.value = ''
  }

  return { enabled, choice, init, accept, decline, reset }
}

// GA sets _ga and _ga_<stream> on the widest domain it can (".tom.archi" for
// "lights.tom.archi"), so expire them on the host and every parent domain.
function clearGaCookies() {
  const parts = location.hostname.split('.')
  const domains = ['']
  for (let i = 0; i < parts.length - 1; i++) domains.push(`.${parts.slice(i).join('.')}`)
  for (const cookie of document.cookie.split(';')) {
    const name = cookie.split('=')[0].trim()
    if (!name.startsWith('_ga')) continue
    for (const domain of domains) {
      document.cookie = `${name}=; Max-Age=0; path=/${domain ? `; domain=${domain}` : ''}`
    }
  }
}
