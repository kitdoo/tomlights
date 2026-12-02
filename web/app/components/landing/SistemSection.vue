<script setup>
import { assets } from '~/config/site.js'

const { t } = useI18n()
const { el, visible } = useRevealOnScroll()
const lightboxIndex = ref(-1)
const images = computed(() => assets.systemImages.map((img) => ({ src: img.src, alt: t(`sistem.images.${img.n}`) })))
</script>

<template>
  <section id="sistem" class="scroll-mt-14 bg-white py-10">
    <div ref="el" class="container-site reveal grid gap-6 lg:grid-cols-[1fr_2fr] lg:gap-12" :class="{ 'is-visible': visible }">
      <div class="grid grid-cols-2 gap-2 sm:gap-3">
        <button
          v-for="(img, i) in images"
          :key="img.src"
          type="button"
          class="group overflow-hidden rounded-lg border border-line focus-visible:outline-2 focus-visible:outline-butter-500"
          :aria-label="`${t('sistem.open')}: ${img.alt}`"
          @click="lightboxIndex = i"
        >
          <NuxtImg
            :src="img.src"
            :alt="img.alt"
            class="aspect-square size-full object-cover transition-transform duration-500 group-hover:scale-105"
            sizes="xs:50vw sm:50vw md:50vw lg:200px xl:200px xxl:300px" format="webp"
            loading="lazy"
          />
        </button>
      </div>
      <div class="flex flex-col justify-center">
        <h2 class="text-section text-center">{{ t('sistem.heading') }}</h2>
        <p class="mt-4 text-lg leading-relaxed text-muted">{{ t('sistem.text') }}</p>
      </div>
    </div>
    <ImageLightbox v-model:index="lightboxIndex" :images="images" />
  </section>
</template>
