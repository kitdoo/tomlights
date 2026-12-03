/**
 * Current regular price and active discount of each product, in one
 * PricesService.GetBatch call. Returns Map<productId, { regularPriceAmount,
 * priceAmount, discountPercentage }>; a product with no price in effect is
 * absent.
 */
export async function currentPrices(event, productIds) {
  const ids = [...new Set(productIds)]
  if (!ids.length) return new Map()
  const res = await adminCall(event, pricesClient(), 'GetBatch', { productIds: ids })
  return new Map((res.items || []).map((q) => [q.productId, {
    // oldPriceAmount is the regular price while a discount is active.
    regularPriceAmount: q.oldPriceAmount ?? q.priceAmount,
    priceAmount: q.priceAmount,
    discountPercentage: q.discountPercentage ?? undefined,
  }]))
}

/** Fields the admin form may send on create/update. system, type and model
 * are accepted on create only (the backend ignores them on update); the SKU
 * is always generated. */
export function productFields(fields = {}) {
  const out = {}
  for (const key of ['name', 'slug', 'category', 'system', 'type', 'model', 'shortDescription', 'priceOnRequest', 'published', 'featured', 'sortPosition']) {
    if (fields[key] !== undefined) out[key] = fields[key]
  }
  if (Array.isArray(fields.images)) {
    out.images = fields.images.map((img) => ({ path: String(img.path || ''), alt: String(img.alt || '') }))
  }
  if (Array.isArray(fields.details)) {
    out.details = fields.details.map((d) => ({ label: String(d.label || ''), value: String(d.value || '') }))
  }
  // '' takes the product out of its family (update only).
  if (typeof fields.familyId === 'string') out.familyId = fields.familyId
  if (Array.isArray(fields.variantAxes)) out.variantAxes = fields.variantAxes.map((a) => String(a).trim()).filter(Boolean)
  return out
}

/** Max members read for one family. */
const FAMILY_LIMIT = 200

/** Active members of a family, in sort order. */
export async function familyMembers(event, familyId) {
  const res = await adminCall(event, productsClient(), 'List', {
    sort: { field: 'FIELD_SORT_POSITION', direction: 'SORT_DIRECTION_ASC' },
    pagination: { limit: FAMILY_LIMIT },
    filter: { familyIds: [familyId] },
  })
  return res.items || []
}

/** details with each axis label set to values[label] (replaced or appended). */
export function withVariantValues(details, values) {
  const out = (details || []).map((d) => ({ label: d.label, value: d.value }))
  for (const [label, value] of Object.entries(values || {})) {
    const existing = out.find((d) => d.label === label)
    if (existing) existing.value = value
    else out.push({ label, value })
  }
  return out
}

/** { code, message } of a per-item failure in a bulk operation; the admin
 * UI turns it into Serbian text (useErrorMessage). */
export function failureError(err) {
  const mapped = err?.data?.error ? err : mapGrpcError(err)
  return mapped.data?.error || { code: 'INTERNAL', message: '' }
}
