<script setup>
const { t } = useI18n()
const open = defineModel('open', { type: Boolean, default: false })

function onKey(e) {
  if (e.key === 'Escape') open.value = false
}
watch(open, (v) => {
  if (import.meta.server) return
  document.documentElement.style.overflow = v ? 'hidden' : ''
  if (v) window.addEventListener('keydown', onKey)
  else window.removeEventListener('keydown', onKey)
})
onUnmounted(() => {
  if (import.meta.client) {
    document.documentElement.style.overflow = ''
    window.removeEventListener('keydown', onKey)
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="open" class="fixed inset-0 z-[70] flex flex-col bg-ink text-white" role="dialog" aria-modal="true">
        <div class="container-site flex h-16 items-center justify-between">
          <span class="text-lg font-bold tracking-wide">TOM <span class="font-light">lights</span></span>
          <button type="button" class="p-2" :aria-label="t('nav.close')" @click="open = false">
            <UIcon name="i-lucide-x" class="size-7" />
          </button>
        </div>
        <div class="container-site flex flex-1 items-center">
          <SiteNav orientation="vertical" inverse class="text-3xl" @navigate="open = false" />
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
