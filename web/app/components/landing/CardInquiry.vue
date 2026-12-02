<script setup>
// "+ U upit" on a catalog card: adds the picked variant (or the product) to
// the inquiry form below; a toast confirms, with a link to the form.
const { t } = useI18n()
const { skus, addFromCatalog } = useInquiry()
const props = defineProps({
  item: { type: Object, required: true },
  member: { type: Object, required: true },
})

const product = computed(() => inquiryProduct(props.member, props.item))
const added = computed(() => skus.value.has(props.member.sku))
</script>

<template>
  <button
    v-if="member.sku"
    type="button"
    class="inline-flex max-w-full items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
    :class="added ? 'border-ink bg-ink text-white' : 'border-line bg-white hover:border-ink'"
    :aria-label="t('inquiry.addLabel', { name: product.name })"
    @click="addFromCatalog(product)"
  >
    <UIcon :name="added ? 'i-lucide-check' : 'i-lucide-plus'" class="size-3.5 shrink-0" />
    <span>{{ t(added ? 'inquiry.inForm' : 'inquiry.addToForm') }}</span>
  </button>
</template>
