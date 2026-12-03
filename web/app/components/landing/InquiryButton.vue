<script setup>
// Envelope in the header: opens the inquiry drawer; the badge counts the
// products picked so far.
const { t } = useI18n()
const { rows, openForm } = useInquiry()
defineProps({
  // Icon size class, to match the header's menu icon.
  size: { type: String, default: 'size-6' },
})
</script>

<template>
  <button type="button" class="relative p-2" :aria-label="t('inquiry.openLabel', { n: rows.length })" @click="openForm()">
    <UIcon name="i-lucide-mail" :class="size" />
    <span
      v-if="rows.length"
      class="absolute right-0 top-0 flex h-4 min-w-4 items-center justify-center rounded-full bg-ink px-1 text-[10px] font-bold text-white"
      aria-hidden="true"
    >{{ rows.length }}</span>
  </button>
</template>
