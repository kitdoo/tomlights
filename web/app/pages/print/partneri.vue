<script setup>
// Printed partner programme terms for architects and designers. Saved as
// PDF by scripts/print-pdf.mjs (not published on the site).
import { assets, contacts } from '~/config/site.js'
import { PARTNER_PERCENT } from '~/config/print.js'

definePageMeta({ layout: 'print' })

const { t, tm, rt } = useI18n()
useHead({ title: () => `${t('print.partneri.metaTitle')} | TOM lights` })

const percent = { percent: PARTNER_PERCENT }
const pairs = (key) => tm(key).map((i) => ({ term: rt(i.term), text: rt(i.text, percent) }))
const benefits = computed(() => pairs('print.partneri.benefits'))
const terms = computed(() => pairs('print.partneri.terms'))
const steps = computed(() => tm('print.partneri.steps').map((s) => rt(s, percent)))
const edition = printDate('month')
</script>

<template>
  <div>
    <header class="grid grid-cols-[1fr_70mm] gap-[8mm]">
      <div>
        <p class="print-wordmark text-[16pt]">TOM <span class="rounded-sm bg-butter-300 px-[1.5mm]">lights</span></p>
        <p class="print-eyebrow mt-[10mm]">{{ t('print.partneri.eyebrow') }}</p>
        <h1 class="print-h1 mt-[2mm] text-[28pt]">{{ t('print.partneri.title') }}</h1>
        <p class="mt-[5mm] text-[10.5pt] leading-relaxed text-ink/85">{{ t('print.partneri.lead') }}</p>
      </div>
      <img :src="assets.systemImages[0].src" :alt="t('sistem.images.1')" class="h-[78mm] w-full rounded-lg object-cover" loading="eager">
    </header>

    <section class="mt-[9mm]">
      <h2 class="print-h2 keep-next text-[16pt]">{{ t('print.partneri.benefitsTitle') }}</h2>
      <div class="mt-[4mm] grid grid-cols-2 gap-[3mm]">
        <div
          v-for="(b, i) in benefits"
          :key="b.term"
          class="keep rounded-lg border p-[4mm]"
          :class="i === 0 ? 'col-span-2 border-butter-400 bg-butter-300' : 'border-line'"
        >
          <p class="font-semibold" :class="{ 'text-[12pt]': i === 0 }">{{ b.term }}</p>
          <p class="mt-[1mm] text-ink/85">{{ b.text }}</p>
        </div>
      </div>
    </section>

    <section class="mt-[9mm] grid grid-cols-2 gap-[8mm]">
      <div class="keep">
        <h2 class="print-h2 text-[16pt]">{{ t('print.partneri.stepsTitle') }}</h2>
        <ol class="mt-[4mm] space-y-[2.5mm]">
          <li v-for="(s, i) in steps" :key="i" class="flex gap-[3mm]">
            <span class="flex size-[6mm] shrink-0 items-center justify-center rounded-full bg-ink text-[8pt] font-semibold text-white">{{ i + 1 }}</span>
            <span class="pt-[0.5mm] text-ink/85">{{ s }}</span>
          </li>
        </ol>
      </div>
      <div class="keep">
        <h2 class="print-h2 text-[16pt]">{{ t('print.partneri.termsTitle') }}</h2>
        <dl class="mt-[4mm] divide-y divide-line border-y border-line">
          <div v-for="item in terms" :key="item.term" class="py-[2.2mm]">
            <dt class="font-semibold">{{ item.term }}</dt>
            <dd class="mt-[0.5mm] text-ink/85">{{ item.text }}</dd>
          </div>
        </dl>
      </div>
    </section>

    <section class="keep mt-[9mm] grid grid-cols-[1fr_80mm] gap-[8mm] rounded-lg bg-ink p-[7mm] text-white">
      <div>
        <h2 class="print-h2 text-[16pt]">{{ t('print.partneri.contactTitle') }}</h2>
        <p class="mt-[2mm] text-white/85">{{ t('print.partneri.contactLead') }}</p>
        <p class="mt-[6mm] text-[8pt] text-white/60">{{ contacts.company }} · {{ edition }}</p>
      </div>
      <PrintContacts dark />
    </section>
  </div>
</template>
