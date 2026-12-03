<script setup>
import { assets, SYSTEM_WIDTHS } from '~/config/site.js'

const { t } = useI18n()
const { el, visible } = useRevealOnScroll()
const images = computed(() => assets.systemImages.map((img) => ({ src: img.src, alt: t(`sistem.images.${img.n}`) })))
</script>

<template>
  <section id="sistem" class="scroll-mt-14 bg-white py-10">
    <div ref="el" class="container-site reveal grid gap-6 md:grid-cols-2 md:gap-8 lg:grid-cols-[1fr_2fr] lg:gap-12" :class="{ 'is-visible': visible }">
      <div class="grid grid-cols-2 gap-2 self-center sm:gap-3">
        <div v-for="img in images" :key="img.src" class="aspect-square overflow-hidden rounded-lg border border-line">
          <img
            :src="staticSrc(img.src, 400)"
            :srcset="staticSrcset(img.src, SYSTEM_WIDTHS)"
            sizes="(min-width: 1536px) 300px, (min-width: 1024px) 200px, (min-width: 768px) 25vw, 50vw"
            :alt="img.alt"
            class="aspect-square size-full object-cover"
            loading="lazy"
            decoding="async"
          >
        </div>
      </div>
      <div class="flex flex-col justify-center">
        <h2 class="text-section text-center">{{ t('sistem.heading') }}</h2>
        <p class="mt-4 text-base leading-relaxed text-muted lg:text-lg">{{ t('sistem.text') }}</p>
      </div>
    </div>
  </section>
</template>
