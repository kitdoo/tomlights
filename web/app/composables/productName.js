/** A variant's values for its family's axes, in axis order ("20 W", "crna"). */
export function variantValues(product) {
  if (!product?.familyId) return []
  return (product.variantAxes || [])
    .map((axis) => product.details?.find((d) => d.label === axis)?.value)
    .filter(Boolean)
}

/** Name with variant values, e.g. "Spot S · 20 W · crna". */
export function productDisplayName(product) {
  return [product?.name, ...variantValues(product)].filter(Boolean).join(' · ')
}
