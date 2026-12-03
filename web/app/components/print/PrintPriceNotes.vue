<script setup>
// Currency and terms under the printed prices.
const { t, tm, rt } = useI18n()

const notes = computed(() => tm('print.cenovnik.notes').map((n) => rt(n)))
</script>

<template>
  <div class="keep text-[8.5pt]">
    <p class="font-semibold">{{ t('print.cenovnik.currency') }}</p>
    <ul class="mt-[2mm] space-y-[1mm] text-ink/85">
      <li v-for="n in notes" :key="n">{{ n }}</li>
    </ul>
  </div>
</template>
