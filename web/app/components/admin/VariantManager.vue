<script setup>
// Variant family of one product: the members table and the dialog that
// generates new variants from parameter values (Snaga × Dužina ...). Each
// variant is a full product with its own SKU, price and photos. The color
// is not a parameter: it stays a detail listing every color ("crna, bela").
import { AXIS_LABELS, COLOR_LABEL } from '~/config/catalog.js'
import { assets } from '~/config/site.js'

const MAX_AXES = 5

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
const props = defineProps({
  product: { type: Object, required: true },
})
const emit = defineEmits(['changed'])

const inFamily = computed(() => !!props.product.familyId)
const members = ref([])
const loadingMembers = ref(false)

async function loadMembers() {
  if (!inFamily.value) {
    members.value = []
    return
  }
  loadingMembers.value = true
  try {
    const res = await api('/api/admin/products', { query: { familyId: props.product.familyId, limit: 200, withPrices: 1 } })
    members.value = res.items
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    loadingMembers.value = false
  }
}
watch(() => [props.product.id, props.product.familyId, props.product.etag], loadMembers, { immediate: true })

async function detach(member) {
  if (!window.confirm(t('admin.variants.confirmDetach'))) return
  try {
    await api(`/api/admin/products/${member.id}/family`, { method: 'POST', body: { action: 'detach' } })
    emit('changed')
    await loadMembers()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}

// --- generate dialog ---------------------------------------------------
const open = ref(false)
const saving = ref(false)
const axes = ref([]) // [{ label, values: [], draft: '' }]
const sourceValues = reactive({})
const rows = ref([]) // [{ key, values, price, include }]
const publish = ref(true)
const sourcePrice = ref('')

const valueOf = (p, label) => p.details?.find((d) => d.label === label)?.value || ''
const comboKey = (values, labels) => labels.map((l) => values[l] || '').join('\u0000')

async function openDialog() {
  const labels = inFamily.value ? props.product.variantAxes || [] : []
  axes.value = labels.length
    ? labels.map((label) => ({ label, values: [...new Set(members.value.map((m) => valueOf(m, label)).filter(Boolean))], draft: '' }))
    : [{ label: '', values: [], draft: '' }]
  publish.value = !!props.product.published
  sourcePrice.value = ''
  open.value = true
  try {
    const p = await api(`/api/admin/products/${props.product.id}`, { query: { withPrice: 1 } })
    if (p.regularPriceAmount) sourcePrice.value = formatAmount(p.regularPriceAmount)
  } catch {
    // No price to pre-fill.
  }
  rebuildRows()
}

function addValue(axis) {
  for (const v of axis.draft.split(',').map((s) => s.trim()).filter(Boolean)) {
    if (!axis.values.includes(v)) axis.values.push(v)
  }
  axis.draft = ''
  rebuildRows()
}
function removeValue(axis, value) {
  axis.values = axis.values.filter((v) => v !== value)
  rebuildRows()
}
function addAxis() {
  if (axes.value.length < MAX_AXES) axes.value.push({ label: '', values: [], draft: '' })
}
function removeAxis(i) {
  axes.value.splice(i, 1)
  rebuildRows()
}

const activeAxes = computed(() => axes.value.filter((a) => a.label.trim() && a.values.length))
const labels = computed(() => activeAxes.value.map((a) => a.label.trim()))
const colorAxis = computed(() => axes.value.some((a) => a.label.trim().toLowerCase() === COLOR_LABEL.toLowerCase()))

// The product keeps its current value per parameter (or the first one).
watch(activeAxes, (list) => {
  for (const a of list) {
    const label = a.label.trim()
    if (!a.values.includes(sourceValues[label])) {
      const current = valueOf(props.product, label)
      sourceValues[label] = a.values.includes(current) ? current : a.values[0]
    }
  }
}, { deep: true, immediate: true })

// Every combination except this product's and the family's existing ones;
// already typed prices survive a rebuild.
function rebuildRows() {
  const list = activeAxes.value
  if (!list.length) {
    rows.value = []
    return
  }
  let combos = [{}]
  for (const a of list) {
    combos = combos.flatMap((c) => a.values.map((v) => ({ ...c, [a.label.trim()]: v })))
  }
  const taken = new Set(members.value.filter((m) => m.id !== props.product.id).map((m) => comboKey(
    Object.fromEntries(labels.value.map((l) => [l, valueOf(m, l)])), labels.value)))
  taken.add(comboKey(sourceValues, labels.value))
  const previous = new Map(rows.value.map((r) => [r.key, r]))
  rows.value = combos
    .map((values) => ({ values, key: comboKey(values, labels.value) }))
    .filter((r) => !taken.has(r.key))
    .map((r) => previous.get(r.key) || { ...r, price: sourcePrice.value, include: true })
}
watch(sourceValues, rebuildRows, { deep: true })
watch(() => axes.value.map((a) => a.label), rebuildRows)
watch(sourcePrice, (price, old) => {
  for (const r of rows.value) if (!r.price || r.price === old) r.price = price
})

const selectedRows = computed(() => rows.value.filter((r) => r.include))
const comboLabel = (values) => labels.value.map((l) => values[l]).join(' · ')

async function submit() {
  saving.value = true
  try {
    const res = await api(`/api/admin/products/${props.product.id}/variants`, {
      method: 'POST',
      body: {
        axes: labels.value,
        sourceValues: { ...sourceValues },
        publish: publish.value,
        variants: selectedRows.value.map((r) => ({ values: r.values, priceAmount: parseAmount(r.price) ?? undefined })),
      },
    })
    toast.add({ title: t('admin.variants.created', { n: res.created.length }), color: 'success' })
    if (res.failed.length) {
      toast.add({
        title: t('admin.variants.failed', { list: res.failed.map((f) => `${comboLabel(f.values)}: ${errorMessage({ data: { error: f.error } })}`).join('; ') }),
        color: 'error',
      })
    }
    open.value = false
    emit('changed')
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="space-y-4 rounded-lg border border-line bg-white p-4">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="font-semibold">{{ inFamily ? t('admin.variants.members') : t('admin.variants.title') }}</h2>
        <p v-if="inFamily" class="mt-1 text-sm text-muted">
          {{ t('admin.variants.parameters') }}: {{ (product.variantAxes || []).join(', ') }}
        </p>
        <p v-else class="mt-1 max-w-2xl text-sm text-muted">{{ t('admin.variants.intro') }}</p>
      </div>
      <UButton icon="i-lucide-copy-plus" color="primary" @click="openDialog">
        {{ inFamily ? t('admin.variants.add') : t('admin.variants.create') }}
      </UButton>
    </div>

    <div v-if="inFamily" class="overflow-x-auto">
      <table class="w-full min-w-[640px] text-left text-sm" :class="{ 'opacity-60': loadingMembers }">
        <thead class="text-xs uppercase tracking-wide text-muted">
          <tr>
            <th class="py-2 pr-3">{{ t('admin.products.thumbnail') }}</th>
            <th class="py-2 pr-3">{{ t('admin.variants.variant') }}</th>
            <th class="py-2 pr-3">{{ t('admin.products.sku') }}</th>
            <th class="py-2 pr-3 text-right">{{ t('admin.products.currentPrice') }}</th>
            <th class="py-2 pr-3">{{ t('admin.products.published') }}</th>
            <th class="py-2" />
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in members" :key="m.id" class="border-t border-line">
            <td class="py-2 pr-3">
              <img :src="m.images?.[0]?.path || assets.productPlaceholder" alt="" class="size-12 rounded-md border border-line object-cover" />
            </td>
            <td class="py-2 pr-3">
              <NuxtLink :to="`/admin/products/${m.id}`" class="font-medium hover:underline">{{ variantValues(m).join(' · ') || m.name }}</NuxtLink>
              <UBadge v-if="m.id === product.id" color="neutral" variant="subtle" size="sm" class="ml-2">{{ t('admin.variants.current') }}</UBadge>
            </td>
            <td class="py-2 pr-3 text-muted">{{ m.sku || '—' }}</td>
            <td class="py-2 pr-3 text-right whitespace-nowrap">
              <span v-if="m.priceOnRequest" class="text-muted">{{ t('katalog.priceOnRequest') }}</span>
              <span v-else-if="m.priceAmount">{{ formatMoney(m.priceAmount) }}</span>
              <span v-else class="text-muted">{{ t('admin.prices.noPrice') }}</span>
            </td>
            <td class="py-2 pr-3">{{ m.published ? t('admin.common.yes') : t('admin.common.no') }}</td>
            <td class="py-2 text-right">
              <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-unlink" @click="detach(m)">{{ t('admin.variants.detach') }}</UButton>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <UModal v-model:open="open" :title="inFamily ? t('admin.variants.add') : t('admin.variants.create')" :ui="{ content: 'sm:max-w-3xl' }">
      <template #body>
        <div class="space-y-6">
          <div class="space-y-3">
            <h3 class="text-sm font-semibold">{{ t('admin.variants.parameters') }}</h3>
            <div v-for="(axis, i) in axes" :key="i" class="space-y-2 rounded-md border border-line p-3">
              <div class="flex gap-2">
                <UInput
                  v-model="axis.label"
                  :placeholder="t('admin.variants.parameterPlaceholder')"
                  list="variant-axis-labels"
                  :disabled="inFamily"
                  class="w-48"
                />
                <UInput
                  v-model="axis.draft"
                  :placeholder="t('admin.variants.valuePlaceholder')"
                  class="flex-1"
                  @keydown.enter.prevent="addValue(axis)"
                  @blur="axis.draft.trim() && addValue(axis)"
                />
                <UButton v-if="!inFamily && axes.length > 1" color="neutral" variant="ghost" icon="i-lucide-x" :aria-label="t('admin.common.delete')" @click="removeAxis(i)" />
              </div>
              <p v-if="axis.label.trim().toLowerCase() === COLOR_LABEL.toLowerCase()" class="text-sm text-error">{{ t('admin.variants.colorNotAxis') }}</p>
              <div v-if="axis.values.length" class="flex flex-wrap gap-1.5">
                <span v-for="v in axis.values" :key="v" class="inline-flex items-center gap-1 rounded-md border border-line px-2 py-0.5 text-sm">
                  {{ v }}
                  <button type="button" class="text-muted hover:text-ink" :aria-label="t('admin.common.delete')" @click="removeValue(axis, v)">
                    <UIcon name="i-lucide-x" class="size-3.5" />
                  </button>
                </span>
              </div>
            </div>
            <UButton v-if="!inFamily && axes.length < MAX_AXES" color="neutral" variant="link" icon="i-lucide-plus" class="px-0" @click="addAxis">
              {{ t('admin.variants.addParameter') }}
            </UButton>
            <datalist id="variant-axis-labels">
              <option v-for="label in AXIS_LABELS" :key="label" :value="label" />
            </datalist>
          </div>

          <div v-if="activeAxes.length" class="space-y-2">
            <h3 class="text-sm font-semibold">{{ t('admin.variants.thisProduct') }}</h3>
            <div class="flex flex-wrap gap-3">
              <UFormField v-for="a in activeAxes" :key="a.label" :label="a.label.trim()">
                <USelect v-model="sourceValues[a.label.trim()]" :items="a.values" class="w-40" />
              </UFormField>
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex flex-wrap items-end justify-between gap-3">
              <h3 class="text-sm font-semibold">{{ t('admin.variants.combinations') }}</h3>
              <UFormField :label="t('admin.variants.defaultPrice')">
                <UInput v-model="sourcePrice" inputmode="decimal" class="w-40" />
              </UFormField>
            </div>
            <p v-if="!rows.length" class="text-sm text-muted">{{ t('admin.variants.combinationsEmpty') }}</p>
            <table v-else class="w-full text-left text-sm">
              <thead class="text-xs uppercase tracking-wide text-muted">
                <tr>
                  <th class="w-8 py-2" />
                  <th class="py-2 pr-3">{{ t('admin.variants.variant') }}</th>
                  <th class="py-2">{{ t('admin.variants.price') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in rows" :key="r.key" class="border-t border-line" :class="{ 'opacity-50': !r.include }">
                  <td class="py-2"><UCheckbox v-model="r.include" /></td>
                  <td class="py-2 pr-3 font-medium">{{ comboLabel(r.values) }}</td>
                  <td class="py-2"><UInput v-model="r.price" inputmode="decimal" class="w-32" :disabled="!r.include" /></td>
                </tr>
              </tbody>
            </table>
          </div>

          <UCheckbox v-model="publish" :label="t('admin.variants.publish')" />
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" @click="open = false">{{ t('admin.common.cancel') }}</UButton>
          <UButton color="primary" :loading="saving" :disabled="!selectedRows.length || colorAxis" @click="submit">
            {{ t('admin.variants.submit', { n: selectedRows.length }) }}
          </UButton>
        </div>
      </template>
    </UModal>
  </section>
</template>
