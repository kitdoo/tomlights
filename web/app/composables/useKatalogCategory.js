// The landing catalog's tab, kept across navigation (KatalogSection.vue).
// openCategory switches it from another page: the section loads that tab
// when it mounts with no items.
export function useKatalogCategory() {
  const category = useState('katalog-category', () => '')
  const items = useState('katalog-items', () => null)
  const nextCursor = useState('katalog-cursor', () => '')

  function openCategory(value) {
    category.value = value
    items.value = []
    nextCursor.value = ''
    return navigateTo('/#katalog')
  }

  return { category, items, nextCursor, openCategory }
}
