// Public shape of a catalog item — what the landing page and the printed
// documents render: no etag, timestamps or internal flags. A family carries
// its published variants (each priced) and the detail labels the visitor
// picks between.
export function toPublicCatalogItem(item) {
  const p = item.product
  const variants = (item.variants || []).map(toPublicCatalogItem)
  return {
    id: p.id,
    slug: p.slug,
    sku: p.sku || undefined,
    name: p.name,
    shortDescription: p.shortDescription,
    category: p.category,
    system: p.system,
    type: p.type,
    images: (p.images || []).map((img) => ({ path: img.path, alt: img.alt })),
    details: (p.details || []).map((d) => ({ label: d.label, value: d.value })),
    priceOnRequest: p.priceOnRequest,
    // Already ordered for realized projects: the card shows "Popularno".
    featured: p.featured || undefined,
    priceAmount: item.priceAmount ?? undefined,
    oldPriceAmount: item.oldPriceAmount ?? undefined,
    discountPercentage: item.discountPercentage ?? undefined,
    lowestPrice30dAmount: item.lowestPrice30dAmount ?? undefined,
    ...(variants.length > 1 ? { variantAxes: p.variantAxes || [], variants } : {}),
  }
}

const ALL_PAGE_SIZE = 50
const ALL_MAX_PAGES = 40

/**
 * Every published catalog family, in catalog order (all categories).
 * Product pages, the print catalog, sitemap.xml and llms.txt all read it, so
 * the sweep (up to ALL_MAX_PAGES gRPC calls) is cached for a minute and
 * refreshed in the background. Callers must not mutate the result.
 */
export const listAllCatalogItems = defineCachedFunction(fetchAllCatalogItems, {
  name: 'catalog-all',
  getKey: () => 'all',
  maxAge: 60,
  swr: true,
})

async function fetchAllCatalogItems() {
  const items = []
  let cursor
  for (let page = 0; page < ALL_MAX_PAGES; page++) {
    const res = await grpcCall(catalogClient(), 'List', {
      pagination: { limit: ALL_PAGE_SIZE, cursor },
      filter: { categories: [] },
    })
    items.push(...(res.items || []).map(toPublicCatalogItem))
    cursor = res.nextCursor
    if (!cursor) break
  }
  return items
}
