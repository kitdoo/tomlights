<script setup>
// "O sistemu": article on how the magnetic track system works.
import { assets, SYSTEM_WIDTHS } from '~/config/site.js'

const { t, tm, rt } = useI18n()
const config = useRuntimeConfig()
const requestURL = useRequestURL()
const canonical = computed(() => new URL('/o-sistemu', config.public.siteUrl || requestURL.origin).toString())

useSeoMeta({
  title: () => `${t('about.metaTitle')} | TOM lights`,
  description: () => t('about.metaDescription'),
  ogTitle: () => t('about.metaTitle'),
  ogDescription: () => t('about.metaDescription'),
  ogType: 'article',
})
useHead({ link: [{ rel: 'canonical', href: canonical }] })

// Messages are arrays/objects: tm() returns them raw, rt() renders strings.
const sections = computed(() => tm('about.sections').map((s) => ({
  id: rt(s.id),
  title: rt(s.title),
  paragraphs: (s.paragraphs || []).map((p) => rt(p)),
  items: (s.items || []).map((i) => ({ term: rt(i.term), text: rt(i.text) })),
  steps: (s.steps || []).map((p) => rt(p)),
  note: s.note ? rt(s.note) : '',
})))
// A photo after these sections (system/1-4.jpg, same as the Sistem block).
const figures = { princip: 1, komponente: 2, montaza: 3, upravljanje: 4 }
const image = (n) => ({ src: assets.systemImages.find((img) => img.n === n).src, alt: t(`sistem.images.${n}`) })
</script>

<template>
  <div>
    <PageHeader />
    <main class="bg-white">
      <div class="container-site">
        <article class="mx-auto max-w-3xl py-10 lg:py-16">
          <p class="text-sm font-medium uppercase tracking-wide text-muted">{{ t('about.eyebrow') }}</p>
          <h1 class="text-section mt-2">{{ t('about.title') }}</h1>
          <p class="mt-5 text-lg leading-relaxed text-muted">{{ t('about.lead') }}</p>

          <section v-for="s in sections" :id="s.id" :key="s.id" class="mt-12 scroll-mt-20">
            <h2 class="text-2xl font-semibold">{{ s.title }}</h2>
            <p v-for="(p, i) in s.paragraphs" :key="i" class="mt-4 leading-relaxed text-ink/85">{{ p }}</p>
            <dl v-if="s.items.length" class="mt-5 divide-y divide-line border-y border-line">
              <div v-for="item in s.items" :key="item.term" class="grid gap-1 py-4 sm:grid-cols-[10rem_1fr] sm:gap-6">
                <dt class="font-semibold">{{ item.term }}</dt>
                <dd class="leading-relaxed text-ink/85">{{ item.text }}</dd>
              </div>
            </dl>
            <ol v-if="s.steps.length" class="mt-5 space-y-3">
              <li v-for="(step, i) in s.steps" :key="i" class="flex gap-4">
                <span class="flex size-7 shrink-0 items-center justify-center rounded-full bg-ink text-sm font-semibold text-white">{{ i + 1 }}</span>
                <span class="pt-0.5 leading-relaxed text-ink/85">{{ step }}</span>
              </li>
            </ol>
            <p v-if="s.note" class="mt-6 rounded-lg bg-subtle p-4 leading-relaxed">{{ s.note }}</p>
            <figure v-if="figures[s.id] !== undefined" class="mt-8">
              <img
                :src="staticSrc(image(figures[s.id]).src, 800)"
                :srcset="staticSrcset(image(figures[s.id]).src, SYSTEM_WIDTHS)"
                sizes="(min-width: 768px) 768px, 100vw"
                :alt="image(figures[s.id]).alt"
                class="w-full rounded-lg border border-line object-cover"
                loading="lazy"
                decoding="async"
              >
              <figcaption class="mt-2 text-sm text-muted">{{ image(figures[s.id]).alt }}</figcaption>
            </figure>
          </section>

          <div class="mt-12 flex flex-wrap gap-3">
            <UButton to="/#katalog" color="neutral" size="lg">{{ t('about.toCatalog') }}</UButton>
            <UButton to="#kontakt" color="neutral" variant="outline" size="lg" @click="scrollToSection($event, '#kontakt')">{{ t('about.cta') }}</UButton>
          </div>
        </article>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
