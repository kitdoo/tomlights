<script setup>
// Period picker: year and month (or "all months" of the year); the
// "custom period" checkbox swaps them for from/to dates, starting from the
// month or year that was picked. v-model is a period object (usePeriod.js).
const { t } = useI18n()
const model = defineModel({ type: Object, required: true })

const yearOptions = computed(() => periodYears().map((y) => ({ value: y, label: String(y) })))
const monthOptions = computed(() => {
  const name = new Intl.DateTimeFormat('sr-Latn', { month: 'long', timeZone: 'UTC' })
  return [
    { value: ALL_MONTHS, label: t('admin.period.allMonths') },
    ...Array.from({ length: 12 }, (_, i) => {
      const label = name.format(new Date(Date.UTC(2000, i, 1)))
      return { value: i + 1, label: label.charAt(0).toUpperCase() + label.slice(1) }
    }),
  ]
})

watch(() => model.value.custom, (custom) => {
  if (custom && !model.value.from && !model.value.to) Object.assign(model.value, monthPeriodDays(model.value))
})
</script>

<template>
  <div class="flex flex-wrap items-end gap-3">
    <template v-if="!model.custom">
      <UFormField :label="t('admin.period.year')">
        <USelect v-model="model.year" :items="yearOptions" class="w-28" />
      </UFormField>
      <UFormField :label="t('admin.period.month')">
        <USelect v-model="model.month" :items="monthOptions" class="w-40" />
      </UFormField>
    </template>
    <template v-else>
      <UFormField :label="t('admin.common.from')">
        <UInput v-model="model.from" type="date" :max="model.to || undefined" class="w-40" />
      </UFormField>
      <UFormField :label="t('admin.common.to')">
        <UInput v-model="model.to" type="date" :min="model.from || undefined" class="w-40" />
      </UFormField>
    </template>
    <UCheckbox v-model="model.custom" :label="t('admin.period.custom')" class="pb-2" />
  </div>
</template>
