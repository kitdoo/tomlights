<script setup>
// Compact top bar that appears once the hero has scrolled out of view.
const { t } = useI18n()
const heroVisible = useHeroVisibility()
const menuOpen = ref(false)

function toTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
</script>

<template>
  <Transition name="slide">
    <header v-if="!heroVisible" class="fixed inset-x-0 top-0 z-50 border-b border-line bg-white/95 backdrop-blur">
      <div class="container-site flex h-12 items-center justify-between">
        <a href="/" class="text-lg font-bold tracking-wide text-ink" @click.prevent="toTop">TOM <span class="font-light">lights</span></a>
        <div class="flex items-center gap-4 md:gap-6">
          <SiteNav class="hidden md:block" />
          <InquiryButton class="md:-mr-2" />
          <button type="button" class="-mr-2 p-2 md:hidden" :aria-label="t('nav.menu')" @click="menuOpen = true">
            <UIcon name="i-lucide-menu" class="size-6" />
          </button>
        </div>
      </div>
      <MobileMenu v-model:open="menuOpen" />
    </header>
  </Transition>
</template>

<style scoped>
.slide-enter-active, .slide-leave-active { transition: transform 0.25s ease, opacity 0.25s ease; }
.slide-enter-from, .slide-leave-to { transform: translateY(-100%); opacity: 0; }
</style>
