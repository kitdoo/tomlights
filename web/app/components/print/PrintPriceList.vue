<script setup>
// Price table for the printed documents: regular retail price (VAT included,
// as entered in the admin), net price and — for partners only — the partner
// price, by category. Prices come from printPrices().
const { t } = useI18n()
const props = defineProps({
  groups: { type: Array, required: true },
  partner: { type: Boolean, default: false },
})

const columns = computed(() => (props.partner ? 6 : 5))

const rows = computed(() => props.groups.map((g) => ({
  category: g.category,
  lines: g.families.flatMap((f) => f.members.map((m, i) => ({
    key: m.id,
    sku: m.sku || '—',
    name: i === 0 ? f.name : '',
    variant: m.variantLabel,
    price: printPrices(m),
  }))),
})))
</script>

<template>
  <div>
    <table class="w-full border-collapse text-[8.5pt]">
      <thead>
        <tr class="border-b border-ink text-left text-[7.5pt] uppercase tracking-wide text-muted">
          <th class="py-[1.5mm] pr-[2mm] font-semibold">{{ t('print.cenovnik.sku') }}</th>
          <th class="py-[1.5mm] pr-[2mm] font-semibold">{{ t('print.cenovnik.product') }}</th>
          <th class="py-[1.5mm] pr-[2mm] font-semibold">{{ t('print.cenovnik.variant') }}</th>
          <th class="py-[1.5mm] pl-[2mm] text-right font-semibold">{{ t('print.cenovnik.priceVat') }}</th>
          <th class="py-[1.5mm] pl-[2mm] text-right font-semibold">{{ t('print.cenovnik.priceNet') }}</th>
          <th v-if="partner" class="py-[1.5mm] pl-[2mm] text-right font-semibold">{{ t('print.cenovnik.partner') }}</th>
        </tr>
      </thead>
      <tbody v-for="g in rows" :key="g.category">
        <tr class="keep-next">
          <td :colspan="columns" class="pb-[1.5mm] pt-[5mm] text-[10.5pt] font-semibold">{{ t(`katalog.categories.${g.category}`) }}</td>
        </tr>
        <tr v-for="r in g.lines" :key="r.key" class="keep border-b border-line align-top">
          <td class="whitespace-nowrap py-[1.3mm] pr-[2mm] text-muted">{{ r.sku }}</td>
          <td class="py-[1.3mm] pr-[2mm] font-medium">{{ r.name }}</td>
          <td class="py-[1.3mm] pr-[2mm]">{{ r.variant }}</td>
          <template v-if="r.price">
            <td class="whitespace-nowrap py-[1.3mm] pl-[2mm] text-right font-semibold">{{ formatAmount(r.price.gross) }}</td>
            <td class="whitespace-nowrap py-[1.3mm] pl-[2mm] text-right">{{ formatAmount(r.price.net) }}</td>
            <td v-if="partner" class="whitespace-nowrap py-[1.3mm] pl-[2mm] text-right">{{ formatAmount(r.price.partner) }}</td>
          </template>
          <td v-else :colspan="columns - 3" class="py-[1.3mm] pl-[2mm] text-right text-muted">{{ t('print.cenovnik.onRequest') }}</td>
        </tr>
      </tbody>
    </table>

    <PrintPriceNotes :partner="partner" class="mt-[6mm] border-t border-line pt-[4mm]" />
  </div>
</template>
