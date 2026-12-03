<script setup>
import { assets } from '~/config/site.js'

const { t } = useI18n()
const toast = useToast()
const props = defineProps({
  order: { type: Object, default: null },
  saving: { type: Boolean, default: false },
  // readonly: the saved order is shown, not edited, until "Izmeni" (edit);
  // "Otkaži" (cancel) goes back and drops the changes.
  readonly: { type: Boolean, default: false },
})
const emit = defineEmits(['submit', 'edit', 'cancel'])

// Each line keeps the saved snapshot (unitPriceAmount) and an optional
// override typed by the admin (priceInput). An empty override on a new line
// lets the backend take the price in effect on the order date.
function fromOrder(o) {
  return {
    date: toDateInput(o?.orderedAt),
    customer: o?.customer || '',
    note: o?.note || '',
    items: (o?.items || []).map((it) => ({
      productId: it.productId,
      name: it.productName,
      image: it.productImage || '',
      quantity: Number(it.quantity),
      unitPriceAmount: it.unitPriceAmount,
      priceInput: formatAmount(it.unitPriceAmount),
      suggestedAmount: it.unitPriceAmount,
    })),
  }
}

const form = reactive(fromOrder(props.order))
watch(() => props.order, (o) => Object.assign(form, fromOrder(o)))
watch(() => props.readonly, (ro) => { if (ro) Object.assign(form, fromOrder(props.order)) })

// A product already on the order gets +1 quantity instead of a second line.
function addProducts(products) {
  for (const p of products) {
    const line = form.items.find((l) => l.productId === p.id)
    if (line) {
      line.quantity = (Number(line.quantity) || 0) + 1
      continue
    }
    form.items.push({
      productId: p.id,
      name: productDisplayName(p),
      image: p.images?.[0]?.path || '',
      quantity: 1,
      unitPriceAmount: undefined,
      priceInput: '',
      suggestedAmount: p.priceAmount,
    })
  }
}
function removeLine(i) { form.items.splice(i, 1) }

function lineUnit(line) {
  const typed = parseAmount(line.priceInput)
  return typed ?? line.suggestedAmount ?? null
}
function lineTotal(line) {
  const unit = lineUnit(line)
  return unit === null ? null : unit * (Number(line.quantity) || 0)
}
const total = computed(() => form.items.reduce((sum, l) => sum + (lineTotal(l) || 0), 0))

function submit() {
  if (!form.items.length) {
    toast.add({ title: t('admin.orders.needItem'), color: 'warning' })
    return
  }
  emit('submit', {
    orderedAt: fromDateInput(form.date),
    customer: form.customer.trim(),
    note: form.note.trim(),
    items: form.items.map((l) => {
      const typed = parseAmount(l.priceInput)
      return {
        productId: l.productId,
        quantity: Math.max(1, Number(l.quantity) || 1),
        unitPriceAmount: typed ?? l.unitPriceAmount,
      }
    }),
  })
}
</script>

<template>
  <form class="space-y-4" @submit.prevent="submit">
    <!-- Read-only until "Izmeni": a disabled fieldset disables every control
         inside; drag handles are switched off as well. -->
    <fieldset :disabled="readonly" class="min-w-0 space-y-4" :class="{ '[&_[draggable=true]]:pointer-events-none': readonly }">
      <section class="grid gap-4 rounded-lg border border-line bg-white p-4 md:grid-cols-3">
        <UFormField :label="t('admin.orders.date')" required>
          <UInput v-model="form.date" type="date" required class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.orders.customer')" class="md:col-span-2">
          <UInput v-model="form.customer" maxlength="200" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.orders.note')" class="md:col-span-3">
          <UTextarea v-model="form.note" :rows="2" maxlength="2000" class="w-full" />
        </UFormField>
      </section>

      <section class="rounded-lg border border-line bg-white p-4">
        <h2 class="mb-4 font-semibold">{{ t('admin.orders.items') }}</h2>
        <ProductPicker class="mb-4" :in-order="form.items.map((l) => l.productId)" @pick="addProducts" />
        <div class="overflow-x-auto">
          <table class="w-full min-w-[640px] text-left text-sm">
            <thead class="text-xs uppercase tracking-wide text-muted">
              <tr>
                <th class="py-2 pr-3">{{ t('admin.orders.product') }}</th>
                <th class="w-28 py-2 pr-3">{{ t('admin.orders.quantity') }}</th>
                <th class="w-48 py-2 pr-3">{{ t('admin.orders.unitPrice') }}</th>
                <th class="py-2 pr-3 text-right">{{ t('admin.orders.lineTotal') }}</th>
                <th class="w-10" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="(line, i) in form.items" :key="i" class="border-t border-line">
                <td class="py-2 pr-3">
                  <div class="flex items-center gap-3">
                    <img
                      :src="line.image || assets.productPlaceholder"
                      :alt="line.name"
                      class="size-14 shrink-0 rounded-md border border-line bg-subtle object-cover"
                      loading="lazy"
                      decoding="async"
                    />
                    <span class="font-medium">{{ line.name }}</span>
                  </div>
                </td>
                <td class="py-2 pr-3"><UInput v-model.number="line.quantity" type="number" min="1" class="w-24" /></td>
                <td class="py-2 pr-3">
                  <UInput v-model="line.priceInput" inputmode="decimal" :placeholder="line.suggestedAmount ? formatAmount(line.suggestedAmount) : t('katalog.priceOnRequest')" class="w-40" />
                </td>
                <td class="py-2 pr-3 text-right whitespace-nowrap">{{ lineTotal(line) === null ? '—' : formatMoney(lineTotal(line)) }}</td>
                <td class="py-2 text-right">
                  <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" :aria-label="t('admin.common.delete')" @click="removeLine(i)" />
                </td>
              </tr>
            </tbody>
            <tfoot v-if="form.items.length">
              <tr class="border-t-2 border-line font-semibold">
                <td colspan="3" class="py-3 pr-3 text-right">{{ t('admin.orders.total') }}</td>
                <td class="py-3 pr-3 text-right whitespace-nowrap">{{ formatMoney(total) }}</td>
                <td />
              </tr>
            </tfoot>
          </table>
        </div>
        <p class="mt-3 text-xs text-muted">{{ t('admin.orders.unitPriceHint') }}</p>
      </section>
    </fieldset>

    <!-- Destructive actions left, the main button right (easier to reach). -->
    <div class="flex flex-wrap items-center gap-3">
      <slot name="actions" />
      <div class="ml-auto flex flex-wrap gap-2">
        <UButton v-if="readonly" type="button" color="primary" size="lg" icon="i-lucide-pencil" @click="emit('edit')">{{ t('admin.common.edit') }}</UButton>
        <template v-else>
          <UButton v-if="order" type="button" color="neutral" variant="ghost" size="lg" @click="emit('cancel')">{{ t('admin.common.cancel') }}</UButton>
          <UButton type="submit" color="primary" size="lg" :loading="saving" icon="i-lucide-save">{{ t('admin.common.save') }}</UButton>
        </template>
      </div>
    </div>
  </form>
</template>
