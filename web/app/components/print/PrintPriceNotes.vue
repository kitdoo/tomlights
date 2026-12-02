<script setup>
// Currency and terms under the printed prices.
import { PARTNER_PERCENT } from '~/config/print.js'

const { t, tm, rt } = useI18n()
const props = defineProps({
  partner: { type: Boolean, default: false },
})

const notes = computed(() => {
  const list = tm('print.cenovnik.notes').map((n) => rt(n))
  if (props.partner) list.splice(1, 0, t('print.cenovnik.partnerNote', { percent: PARTNER_PERCENT }))
  return list
})
</script>

<template>
  <div class="keep text-[8.5pt]">
    <p class="font-semibold">{{ t('print.cenovnik.currency') }}</p>
    <ul class="mt-[2mm] space-y-[1mm] text-ink/85">
      <li v-for="n in notes" :key="n">{{ n }}</li>
    </ul>
  </div>
</template>
