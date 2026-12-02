/** Adds `is-visible` to the element once it scrolls into view (see .reveal in main.css). */
export function useRevealOnScroll(threshold = 0.15) {
  const el = ref(null)
  const visible = ref(false)

  onMounted(() => {
    if (typeof IntersectionObserver === 'undefined' || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      visible.value = true
      return
    }
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        visible.value = true
        observer.disconnect()
      }
    }, { threshold })
    if (el.value) observer.observe(el.value)
    onUnmounted(() => observer.disconnect())
  })

  return { el, visible }
}
