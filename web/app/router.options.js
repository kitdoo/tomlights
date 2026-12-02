// The landing page always opens at the top: anchor links scroll in place
// (see scrollToSection) and never leave a #hash behind to jump to on reload.
// Back/forward restores the previous position once the page has rendered
// (back from a product page lands on the same card). Coming from a subpage
// to "/#katalog" scrolls to that section once the page has rendered.
const STICKY_BAR_HEIGHT = 56

export default {
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      if (to.path === from.path) return savedPosition
      return new Promise((resolve) => {
        useNuxtApp().hooks.hookOnce('page:finish', () => setTimeout(() => resolve(savedPosition), 50))
      })
    }
    if (to.hash && to.path !== from.path) {
      return new Promise((resolve) => {
        useNuxtApp().hooks.hookOnce('page:finish', () => {
          setTimeout(() => resolve({ el: to.hash, top: STICKY_BAR_HEIGHT, behavior: 'smooth' }), 50)
        })
      })
    }
    return { top: 0 }
  },
}
