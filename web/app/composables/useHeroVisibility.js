/** Shared flag: true while the hero is on screen; the sticky bar shows when it is not. */
export function useHeroVisibility() {
  return useState('hero-visible', () => true)
}
