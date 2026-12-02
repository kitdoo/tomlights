<script setup>
import { DETAIL_LABELS, sortDetails } from '~/config/catalog.js'

const { t } = useI18n()
const details = defineModel({ type: Array, default: () => [] }) // [{ label, value }]
const dragIndex = ref(-1)

function sortStandard() { details.value = sortDetails(details.value) }
function add() { details.value = [...details.value, { label: '', value: '' }] }
function remove(i) { details.value = details.value.filter((_, j) => j !== i) }
function set(i, key, v) { details.value = details.value.map((d, j) => (j === i ? { ...d, [key]: v } : d)) }
function move(from, to) {
  if (to < 0 || to >= details.value.length) return
  const list = [...details.value]
  const [d] = list.splice(from, 1)
  list.splice(to, 0, d)
  details.value = list
}
function onDrop(i) {
  if (dragIndex.value >= 0) move(dragIndex.value, i)
  dragIndex.value = -1
}
</script>

<template>
  <div class="space-y-2">
    <div
      v-for="(d, i) in details"
      :key="i"
      class="flex items-center gap-2"
      draggable="true"
      @dragstart="dragIndex = i"
      @dragover.prevent
      @drop="onDrop(i)"
    >
      <UIcon name="i-lucide-grip-vertical" class="size-4 shrink-0 cursor-grab text-muted" />
      <UInput :model-value="d.label" :placeholder="t('admin.products.detailLabel')" class="w-2/5" maxlength="60" list="detail-labels" @update:model-value="set(i, 'label', $event)" />
      <UInput :model-value="d.value" :placeholder="t('admin.products.detailValue')" class="flex-1" maxlength="200" @update:model-value="set(i, 'value', $event)" />
      <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-chevron-up" :disabled="i === 0" :aria-label="t('admin.products.moveUp')" @click="move(i, i - 1)" />
      <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-chevron-down" :disabled="i === details.length - 1" :aria-label="t('admin.products.moveDown')" @click="move(i, i + 1)" />
      <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" :aria-label="t('admin.common.delete')" @click="remove(i)" />
    </div>
    <datalist id="detail-labels">
      <option v-for="label in DETAIL_LABELS" :key="label" :value="label" />
    </datalist>
    <div class="flex flex-wrap gap-2">
      <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-plus" @click="add">{{ t('admin.products.addDetail') }}</UButton>
      <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-arrow-down-wide-narrow" :disabled="details.length < 2" @click="sortStandard">{{ t('admin.products.sortDetails') }}</UButton>
    </div>
    <p class="text-xs text-muted">{{ t('admin.products.detailsHint') }}</p>
  </div>
</template>
