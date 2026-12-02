<script setup>
// Printed price list on its own. Saved as PDF by scripts/print-pdf.mjs
// (not published on the site); the catalog can also carry it at the end.
import { contacts } from '~/config/site.js'

definePageMeta({ layout: 'print' })

const { t } = useI18n()
useHead({ title: () => `${t('print.cenovnik.metaTitle')} | TOM lights` })

const { groups, error } = await usePrintCatalog()
if (error.value) throw createError({ statusCode: 502, statusMessage: 'Catalog unavailable' })

const validFrom = printDate('day')
</script>

<template>
  <div>
    <header class="flex items-end justify-between border-b-2 border-ink pb-[4mm]">
      <div>
        <p class="print-eyebrow">{{ t('print.cenovnik.subtitle') }}</p>
        <h1 class="print-h1 mt-[1mm] text-[28pt]">{{ t('print.cenovnik.title') }}</h1>
      </div>
      <div class="text-right">
        <p class="print-wordmark text-[16pt]">TOM <span class="rounded-sm bg-butter-300 px-[1.5mm]">lights</span></p>
        <p class="mt-[1mm] text-[8.5pt] text-muted">{{ t('print.cenovnik.validFrom', { date: validFrom }) }}</p>
      </div>
    </header>

    <PrintPriceList :groups="groups" partner class="mt-[6mm]" />

    <section class="keep mt-[8mm] text-[8.5pt]">
      <PrintContacts />
      <p class="mt-[3mm] text-muted">{{ contacts.company }}</p>
    </section>
  </div>
</template>
