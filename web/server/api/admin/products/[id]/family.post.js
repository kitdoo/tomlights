// POST /api/admin/products/:id/family
//   { action: "apply", fields: ["name", "shortDescription", "details", "images", "priceOnRequest"] }
//     copies those fields from this product to the other family members;
//     "details" copies the shared ones only, each member keeps its own values
//     for the variant axes.
//   { action: "detach" } takes this product out of its family.
const APPLICABLE = new Set(['name', 'shortDescription', 'details', 'images', 'priceOnRequest'])

/** Source's shared details, with the member's own value for each axis. */
function mergeDetails(source, member, axes) {
  const own = (member.details || []).filter((d) => axes.includes(d.label))
  const out = (source.details || []).map((d) => {
    if (!axes.includes(d.label)) return { label: d.label, value: d.value }
    const mine = own.find((o) => o.label === d.label)
    return mine ? { label: d.label, value: mine.value } : null
  }).filter(Boolean)
  for (const d of own) {
    if (!out.some((o) => o.label === d.label)) out.push({ label: d.label, value: d.value })
  }
  return out
}

export default defineEventHandler(async (event) => {
  const id = uuidParam(event, 'id')
  const body = await jsonBody(event)

  if (body.action === 'detach') {
    const res = await adminCall(event, productsClient(), 'Update', {
      id,
      familyId: '',
      options: { updateMask: { paths: ['familyId'] } },
    })
    return { product: res.product }
  }

  if (body.action !== 'apply') {
    throw createError({ statusCode: 400, data: { error: { code: 'INVALID_ARGUMENT', message: 'action: apply or detach' } } })
  }
  const fields = (Array.isArray(body.fields) ? body.fields : []).filter((f) => APPLICABLE.has(f))
  const { product: source } = await adminCall(event, productsClient(), 'Get', { id })
  if (!source.familyId || !fields.length) return { updated: 0, failed: [] }

  const axes = source.variantAxes || []
  const members = (await familyMembers(event, source.familyId)).filter((m) => m.id !== source.id)
  let updated = 0
  const failed = []
  for (const m of members) {
    const patch = {}
    for (const f of fields) {
      patch[f] = f === 'details' ? mergeDetails(source, m, axes) : source[f]
    }
    try {
      await adminCall(event, productsClient(), 'Update', {
        id: m.id,
        ...productFields(patch),
        options: { updateMask: { paths: fields } },
      })
      updated++
    } catch (err) {
      failed.push({ id: m.id, error: failureError(err) })
    }
  }
  return { updated, failed }
})
