// POST /api/admin/products/:id/variants
//   { axes: ["Snaga", "Dužina"], sourceValues: { Snaga: "10 W", Dužina: "1 m" },
//     variants: [{ values: { Snaga: "20 W", Dužina: "1 m" }, priceAmount? }], publish }
// Turns the product into (or extends) a variant family: the product gets the
// family id, axes and its own values; each new variant is a copy of it with
// its values (its SKU generated from them) and a regular price from now.
// Per-variant failures are reported, not fatal.
const MAX_VARIANTS = 50

function cleanValues(values, axes) {
  const out = {}
  for (const axis of axes) {
    const v = typeof values?.[axis] === 'string' ? values[axis].trim() : ''
    if (v) out[axis] = v
  }
  return out
}

export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const body = await jsonBody(event)
  const axes = [...new Set((Array.isArray(body.axes) ? body.axes : []).map((a) => String(a).trim()).filter(Boolean))]
  const variants = Array.isArray(body.variants) ? body.variants.slice(0, MAX_VARIANTS) : []
  if (!axes.length || axes.length > 5) {
    throw createError({ statusCode: 400, data: { error: { code: 'INVALID_ARGUMENT', message: 'axes: 1 to 5 labels required' } } })
  }

  const { product: source } = await adminCall(event, productsClient(), 'Get', { id })
  const familyId = source.familyId || crypto.randomUUID()

  const updated = await adminCall(event, productsClient(), 'Update', {
    id,
    familyId,
    variantAxes: axes,
    details: withVariantValues(source.details, cleanValues(body.sourceValues, axes)),
    options: { updateMask: { paths: ['familyId', 'variantAxes', 'details'] } },
  })

  const created = []
  const failed = []
  for (const v of variants) {
    const values = cleanValues(v.values, axes)
    try {
      const res = await adminCall(event, productsClient(), 'Create', {
        ...productFields({
          name: source.name,
          category: source.category,
          system: source.system,
          type: source.type,
          model: source.model,
          shortDescription: source.shortDescription,
          images: source.images,
          details: withVariantValues(source.details, values),
          priceOnRequest: source.priceOnRequest,
          published: !!body.publish,
          sortPosition: source.sortPosition,
          familyId,
          variantAxes: axes,
        }),
      })
      const amount = Number(v.priceAmount)
      if (amount > 0) {
        await adminCall(event, pricesClient(), 'Create', { productId: res.product.id, kind: 'PRICE_KIND_REGULAR', priceAmount: amount })
      }
      created.push(res.product)
    } catch (err) {
      failed.push({ values, error: failureError(err) })
    }
  }
  return { product: updated.product, created, failed }
})
