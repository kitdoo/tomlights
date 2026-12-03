// Proto enum names (tomlights.types.product.ProductCategory), in display order.
export const CATEGORIES = [
  'PRODUCT_CATEGORY_LIGHTS',
  'PRODUCT_CATEGORY_TRACKS',
  'PRODUCT_CATEGORY_CONTROL',
  'PRODUCT_CATEGORY_OTHER',
  'PRODUCT_CATEGORY_MORE',
]

// Proto enum names (tomlights.types.product.ProductSystem / ProductType):
// the first parts of a generated SKU.
export const SYSTEMS = ['PRODUCT_SYSTEM_MAG48', 'PRODUCT_SYSTEM_MAG220', 'PRODUCT_SYSTEM_NONE']
export const PRODUCT_TYPES = [
  'PRODUCT_TYPE_TRACK',
  'PRODUCT_TYPE_LIGHT_SPOT',
  'PRODUCT_TYPE_LIGHT_LINEAR',
  'PRODUCT_TYPE_LIGHT_GRID',
  'PRODUCT_TYPE_LIGHT_PENDANT',
  'PRODUCT_TYPE_LIGHT_DOWN',
  'PRODUCT_TYPE_CONNECTOR',
  'PRODUCT_TYPE_POWER',
  'PRODUCT_TYPE_CONTROL',
  'PRODUCT_TYPE_ACCESSORY',
]

export const ORDER_STATUSES = ['ORDER_STATUS_CREATED', 'ORDER_STATUS_FINISHED']

// Characteristic labels in the order every product card lists them.
export const DETAIL_LABELS = [
  'Sistem', 'Veličina', 'Snaga', 'Napon', 'Temperatura boje', 'CRI', 'Ugao snopa', 'Jačina svetla', 'Upravljanje',
  'Nagib', 'Rotacija', 'Pravac svetla', 'Sijalica', 'Dimenzije', 'Dužina', 'Provodnici', 'Domet',
  'Boja', 'Zaštita', 'Kućište',
]

// Body color is a plain detail ("crna, bela"): one product, one price for
// all its colors, so it is never a variant parameter (the backend refuses it).
export const COLOR_LABEL = 'Boja'
export const AXIS_LABELS = DETAIL_LABELS.filter((label) => label !== COLOR_LABEL)

// The few characteristics a catalog card shows, in priority order; the
// product page lists them all. A card shows the first CARD_DETAILS_MAX the
// product has, falling back to its first details (tracks, control blocks).
export const CARD_DETAILS = ['Sistem', 'Ugao snopa', 'Temperatura boje', 'Dimenzije', 'CRI', 'Boja']
export const CARD_DETAILS_MAX = CARD_DETAILS.length

/** Sorts details by DETAIL_LABELS; unknown labels go just before 'Kućište'. */
export function sortDetails(details) {
  const rank = (label) => {
    const i = DETAIL_LABELS.indexOf(label)
    return i === -1 ? DETAIL_LABELS.length - 1.5 : i
  }
  return [...details].sort((a, b) => rank(a.label) - rank(b.label))
}
