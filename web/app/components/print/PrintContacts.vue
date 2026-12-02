<script setup>
// Contact details block for the printed documents.
import { contacts } from '~/config/site.js'

const { t } = useI18n()
defineProps({
  dark: { type: Boolean, default: false },
})
const rows = computed(() => [
  { label: t('print.common.phone'), value: contacts.phone },
  { label: t('print.common.email'), value: contacts.email },
  { label: t('print.common.website'), value: contacts.website },
  { label: t('print.common.instagram'), value: `@${contacts.instagramHandle}` },
  { label: t('print.common.address'), value: contacts.address },
])
</script>

<template>
  <dl class="grid grid-cols-[24mm_1fr] gap-x-[4mm] gap-y-[2mm]">
    <template v-for="r in rows" :key="r.label">
      <dt :class="dark ? 'text-white/60' : 'text-muted'">{{ r.label }}</dt>
      <dd class="font-semibold">{{ r.value }}</dd>
    </template>
  </dl>
</template>
