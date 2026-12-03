// Variant families on the site: a row of buttons per variant axis (Snaga,
// Boja, ...); the selected variant drives photos, details and price.
const valueOf = (product, axis) => product?.details?.find((d) => d.label === axis)?.value

/**
 * @param item  getter of the catalog family (public shape)
 * @param initialId  id of the member selected first (defaults to the head)
 */
export function useVariantPicker(item, initialId) {
  const variants = computed(() => toValue(item).variants || [])
  const axes = computed(() => toValue(item).variantAxes || [])
  const currentId = ref(toValue(initialId) || toValue(item).id)
  watch(() => toValue(item).id, (id) => { currentId.value = toValue(initialId) || id })
  const current = computed(() => variants.value.find((v) => v.id === currentId.value) || toValue(item))

  // Axes with a real choice, each with its values in variant order.
  const axisRows = computed(() => axes.value
    .map((axis) => ({ axis, values: [...new Set(variants.value.map((v) => valueOf(v, axis)).filter(Boolean))] }))
    .filter((row) => row.values.length > 1))

  // Characteristics whose value differs between the members (Dimenzije when
  // Snaga changes): shown outlined, as values that follow the pick.
  const varying = computed(() => {
    const labels = new Set(variants.value.flatMap((v) => (v.details || []).map((d) => d.label)))
    return new Set([...labels].filter((label) => new Set(variants.value.map((v) => valueOf(v, label))).size > 1))
  })
  const varies = (label) => varying.value.has(label)

  const othersMatch = (v, axis) => axes.value.every((a) => a === axis || valueOf(v, a) === valueOf(current.value, a))
  // A value combines with the current picks on the other axes.
  const available = (axis, value) => variants.value.some((v) => valueOf(v, axis) === value && othersMatch(v, axis))
  const selected = (axis, value) => valueOf(current.value, axis) === value

  // Keeps the other picks when that combination exists, else jumps to the
  // first variant with the value. Returns whether the selection changed.
  function pick(axis, value) {
    const matches = (v) => valueOf(v, axis) === value
    const next = variants.value.find((v) => matches(v) && othersMatch(v, axis)) || variants.value.find(matches)
    if (!next || next.id === currentId.value) return false
    currentId.value = next.id
    return true
  }

  return { variants, axes, current, currentId, axisRows, available, selected, pick, varies }
}

/** "20 W, crna" — a member's values for the family's axes. */
export function variantLabel(item, member) {
  return (item.variantAxes || []).map((axis) => valueOf(member, axis)).filter(Boolean).join(', ')
}
