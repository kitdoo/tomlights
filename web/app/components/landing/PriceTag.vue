<script setup>
const { t } = useI18n()
const props = defineProps({
  item: { type: Object, required: true },
})
const hasPrice = computed(() => !props.item.priceOnRequest && props.item.priceAmount)
const hasDiscount = computed(() => hasPrice.value && props.item.discountPercentage && props.item.oldPriceAmount)
</script>

<template>
  <div>
    <p v-if="!hasPrice" class="text-lg font-semibold">{{ t('katalog.priceOnRequest') }}</p>
    <template v-else-if="hasDiscount">
      <p class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span class="text-xl font-bold">{{ formatMoney(item.priceAmount) }}</span>
        <s class="text-muted">{{ formatMoney(item.oldPriceAmount) }}</s>
      </p>
      <p v-if="item.lowestPrice30dAmount" class="mt-1 text-xs text-muted">
        {{ t('katalog.lowest30d', { price: formatMoney(item.lowestPrice30dAmount) }) }}
      </p>
    </template>
    <p v-else class="text-xl font-bold">{{ formatMoney(item.priceAmount) }}</p>
  </div>
</template>
