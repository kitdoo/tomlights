/** Smooth-scrolls to an in-page section without adding a #hash to the URL. */
export function scrollToSection(event, href) {
  const target = document.querySelector(href)
  if (!target) return
  event.preventDefault()
  const smooth = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
  target.scrollIntoView({ behavior: smooth ? 'smooth' : 'auto', block: 'start' })
}
