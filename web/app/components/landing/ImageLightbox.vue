<script setup>
const { t } = useI18n()
const props = defineProps({
  images: { type: Array, required: true }, // [{ src, alt }]
  // Plain <img> for uploaded photos, which the image optimizer does not serve.
  plain: { type: Boolean, default: false },
})
const index = defineModel('index', { type: Number, default: -1 })
const open = computed(() => index.value >= 0)
const current = computed(() => props.images[index.value])

function close() { index.value = -1 }
function step(delta) {
  index.value = (index.value + delta + props.images.length) % props.images.length
}
function onKey(e) {
  if (!open.value) return
  if (e.key === 'Escape') close()
  if (e.key === 'ArrowRight') step(1)
  if (e.key === 'ArrowLeft') step(-1)
}
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-ink/90 p-4"
      role="dialog"
      aria-modal="true"
      @click.self="close"
    >
      <button type="button" class="absolute right-4 top-4 p-2 text-white" :aria-label="t('nav.close')" @click="close">
        <UIcon name="i-lucide-x" class="size-8" />
      </button>
      <button v-if="images.length > 1" type="button" class="absolute left-2 p-3 text-white sm:left-6" :aria-label="t('sistem.prev')" @click="step(-1)">
        <UIcon name="i-lucide-chevron-left" class="size-9" />
      </button>
      <img v-if="plain" :src="current.src" :alt="current.alt" class="max-h-[85vh] max-w-[90vw] rounded-md object-contain">
      <NuxtImg v-else :src="current.src" :alt="current.alt" class="max-h-[85vh] max-w-[90vw] rounded-md object-contain" sizes="xs:90vw sm:90vw md:90vw lg:90vw xl:90vw" format="webp" />
      <button v-if="images.length > 1" type="button" class="absolute right-2 p-3 text-white sm:right-6" :aria-label="t('sistem.next')" @click="step(1)">
        <UIcon name="i-lucide-chevron-right" class="size-9" />
      </button>
    </div>
  </Teleport>
</template>
