import { CATEGORIES, sortDetails } from '~/config/catalog.js'
import { PARTNER_PERCENT, VAT_PERCENT } from '~/config/print.js'

const valueOf = (product, label) => product.details?.find((d) => d.label === label)?.value

// "6 W", "12 W" ... sort by number when every value starts with one.
function sortValues(values) {
  const nums = values.map((v) => Number.parseFloat(String(v).replace(',', '.')))
  if (nums.some(Number.isNaN)) return values
  return [...values].sort((a, b) => Number.parseFloat(a.replace(',', '.')) - Number.parseFloat(b.replace(',', '.')))
}

/**
 * One printable family: head details in standard order, with each variant
 * axis replaced by all its values; members are the priced variants (or the
 * product itself).
 */
function printFamily(item) {
  const members = item.variants?.length ? item.variants : [item]
  const axes = item.variantAxes || []
  const axisValues = Object.fromEntries(axes.map((axis) => [
    axis,
    sortValues([...new Set(members.map((m) => valueOf(m, axis)).filter(Boolean))]),
  ]))
  const details = sortDetails(item.details || []).map((d) => {
    const values = axisValues[d.label]
    return values && values.length > 1 ? { label: d.label, values } : { label: d.label, value: d.value }
  })
  // Members ordered like their axis values (ascending power, ...).
  const rank = (m) => axes.map((a) => (axisValues[a] || []).indexOf(valueOf(m, a)))
  const ordered = [...members].sort((a, b) => {
    const ra = rank(a)
    const rb = rank(b)
    for (let i = 0; i < ra.length; i++) if (ra[i] !== rb[i]) return ra[i] - rb[i]
    return 0
  })
  return {
    id: item.id,
    name: item.name,
    shortDescription: item.shortDescription,
    image: item.images?.[0],
    details,
    skus: ordered.map((m) => m.sku).filter(Boolean),
    members: ordered.map((m) => ({
      ...m,
      variantLabel: axes.map((a) => valueOf(m, a)).filter(Boolean).join(', '),
    })),
  }
}

/** All published families for the printed documents, grouped by category. */
export async function usePrintCatalog() {
  const { data, error } = await useFetch('/api/catalog-all', { key: 'catalog-all' })
  const groups = computed(() => {
    const items = data.value?.items || []
    return CATEGORIES
      .map((category) => ({ category, families: items.filter((i) => i.category === category).map(printFamily) }))
      .filter((g) => g.families.length)
  })
  return { groups, error }
}

/**
 * Printed prices of one member: regular retail price (VAT included, as
 * entered in the admin; while a discount runs, the catalog price is the
 * discounted one), net and partner price. Null when the price is on request.
 */
export function printPrices(m) {
  const gross = m.priceOnRequest ? null : Number(m.oldPriceAmount ?? m.priceAmount ?? 0) || null
  if (!gross) return null
  const net = Math.round(gross / (1 + VAT_PERCENT / 100))
  return { gross, net, partner: Math.round(net * (1 - PARTNER_PERCENT / 100)) }
}

/** "novembar 2026" / "16.11.2026." in Belgrade time. */
export function printDate(style = 'month') {
  const opts = style === 'month'
    ? { month: 'long', year: 'numeric' }
    : { day: '2-digit', month: '2-digit', year: 'numeric' }
  const text = new Intl.DateTimeFormat('sr-Latn-RS', { timeZone: 'Europe/Belgrade', ...opts }).format(new Date())
  // sr-Latn ends both forms with a dot ("novembar 2026."); keep it only for the full date.
  return style === 'month' ? text.replace(/\.$/, '') : text
}
