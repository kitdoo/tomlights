// The admin app and the print pages are never measured: GA checks
// window['ga-disable-<id>'] on every hit, and it is set before each
// navigation, so the page view GA records on the history change is skipped.
export default defineNuxtPlugin(() => {
  if (!useRuntimeConfig().public.gtag.id) return
  const { disableAnalytics, enableAnalytics } = useGtag()
  const router = useRouter()
  const apply = (path) => {
    if (path.startsWith('/admin') || path.startsWith('/print')) disableAnalytics()
    else enableAnalytics()
  }
  apply(router.currentRoute.value.path)
  router.beforeEach((to) => { apply(to.path) })
})
