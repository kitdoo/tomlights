<script setup>
import { assets } from '~/config/site.js'

const { t } = useI18n()
const heroVisible = useHeroVisibility()
const section = ref(null)
const menuOpen = ref(false)

onMounted(() => {
  if (typeof IntersectionObserver === 'undefined') return
  const observer = new IntersectionObserver(([entry]) => {
    heroVisible.value = entry.isIntersecting
  }, { threshold: 0 })
  observer.observe(section.value)
  onUnmounted(() => observer.disconnect())
})
</script>

<template>
  <section ref="section" class="relative isolate flex h-screen min-h-[560px] flex-col overflow-hidden bg-white text-ink">
    <NuxtImg
      :src="assets.hero"
      :alt="t('hero.imageAlt')"
      class="absolute inset-0 -z-10 size-full object-cover"
      sizes="xs:100vw sm:100vw md:100vw lg:100vw xl:100vw xxl:100vw" format="webp"
      preload
      fetchpriority="high"
      loading="eager"
    />

    <div class="container-site flex flex-1 flex-col py-6 lg:py-8">
      <div class="flex items-baseline justify-between gap-6">
        <p class="text-3xl font-bold tracking-tight lg:text-4xl">TOM <span class="font-light">lights</span></p>
        <div class="flex items-center gap-4 self-center md:gap-8">
          <SiteNav class="hidden text-lg md:block" />
          <InquiryButton size="size-7" class="md:-mr-2" />
          <button type="button" class="-mr-2 p-2 md:hidden" :aria-label="t('nav.menu')" @click="menuOpen = true">
            <UIcon name="i-lucide-menu" class="size-8" />
          </button>
        </div>
      </div>

      <h1 class="text-hero mx-auto mt-8 text-center lg:mt-10">{{ t('hero.title') }}</h1>
    </div>

    <a
      href="#sistem"
      class="absolute bottom-6 left-1/2 -translate-x-1/2 p-2 text-ink/70 transition-colors hover:text-ink"
      :aria-label="t('nav.scrollDown')"
      @click="scrollToSection($event, '#sistem')"
    >
      <UIcon name="i-lucide-chevron-down" class="size-8 motion-safe:animate-bounce" />
    </a>

    <MobileMenu v-model:open="menuOpen" />
  </section>
</template>
