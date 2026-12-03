<script setup>
// Header for subpages (O sistemu, products): logo back to the
// landing page and the shared menu, in the sticky bar's style.
const { t } = useI18n()
const menuOpen = ref(false)
</script>

<template>
  <header class="sticky top-0 z-50 border-b border-line bg-white/95 backdrop-blur">
    <div class="container-site flex h-14 items-center justify-between">
      <NuxtLink to="/" class="text-xl font-bold tracking-tight text-ink" :aria-label="t('nav.home')">TOM <span class="font-light">lights</span></NuxtLink>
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
</template>
