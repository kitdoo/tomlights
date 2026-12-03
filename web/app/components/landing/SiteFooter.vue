<script setup>
import { assets, contacts, telHref } from '~/config/site.js'

const { t } = useI18n()
const year = new Date().getFullYear()
// Tapping the email copies it instead of opening a mail app.
const { copied, copyEmail } = useCopyEmail()


// The logo scrolls to the top of the landing page, or leads back to it.
const route = useRoute()
function toTop(event) {
  if (route.path !== '/') return
  event.preventDefault()
  window.scrollTo({ top: 0, behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
}
</script>

<template>
  <footer id="kontakt" class="scroll-mt-14 bg-ink pt-8 text-white lg:pt-10">
    <div class="container-site flex flex-col gap-8 pb-8 md:flex-row md:items-start md:justify-between lg:pb-10">
      <!-- Desktop: the column is as tall as the three contact lines (3 × 24px
           + 2 × 12px gaps), so the address sits on the line of the last one. -->
      <div class="flex flex-col md:h-24 md:justify-between">
        <NuxtLink to="/" class="text-3xl font-bold leading-none tracking-tight lg:text-4xl" @click="toTop">TOM <span class="font-light">lights</span></NuxtLink>
        <a :href="contacts.mapsUrl" target="_blank" rel="noopener" class="mt-3 flex items-center gap-3 text-white/80 md:mt-0 transition-colors hover:text-white">
          <UIcon name="i-lucide-map-pin" class="size-5 shrink-0 text-white/60" />{{ contacts.address }}
        </a>
      </div>

      <!-- Desktop: as tall as the contacts column, so the privacy link sits on
           the line of the last contact (Instagram). -->
      <nav :aria-label="t('footer.links')" class="flex flex-col md:h-24 md:justify-between">
        <ul class="space-y-3">
          <li><NuxtLink to="/o-sistemu" class="transition-colors hover:text-white/70">{{ t('footer.about') }}</NuxtLink></li>
          <li>
            <a :href="assets.catalogPdf" target="_blank" rel="noopener" class="inline-flex items-center gap-2 transition-colors hover:text-white/70">
              {{ t('footer.catalogPdf') }}<UIcon name="i-lucide-external-link" class="size-4 text-white/60" />
            </a>
          </li>
        </ul>
        <NuxtLink to="/politika-privatnosti" class="mt-3 text-sm text-white/70 transition-colors hover:text-white md:mt-0">{{ t('footer.privacy') }}</NuxtLink>
      </nav>

      <div>
        <h2 class="sr-only">{{ t('nav.kontakt') }}</h2>
        <ul class="space-y-3 md:text-right">
          <li>
            <button
              type="button"
              class="inline-flex cursor-copy items-center gap-3 transition-colors hover:text-white/70 md:flex-row-reverse"
              :aria-label="t('footer.copyEmail', { email: contacts.email })"
              @click="copyEmail"
            >
              <UIcon :name="copied ? 'i-lucide-check' : 'i-lucide-mail'" class="size-5 shrink-0 text-white/60" />{{ contacts.email }}
            </button>
          </li>
          <li>
            <a :href="telHref" class="inline-flex items-center gap-3 transition-colors hover:text-white/70 md:flex-row-reverse">
              <UIcon name="i-lucide-phone" class="size-5 shrink-0 text-white/60" />{{ contacts.phone }}
            </a>
          </li>
          <li>
            <a :href="contacts.instagramUrl" target="_blank" rel="noopener" class="inline-flex items-center gap-3 transition-colors hover:text-white/70 md:flex-row-reverse">
              <UIcon name="i-lucide-instagram" class="size-5 shrink-0 text-white/60" />@{{ contacts.instagramHandle }}
            </a>
          </li>
        </ul>
      </div>
    </div>

    <div class="border-t border-white/10">
      <div class="container-site flex items-center justify-between py-2">
        <NuxtLink
          to="/admin/login"
          rel="nofollow"
          :aria-label="t('footer.admin')"
          class="inline-flex size-9 items-center justify-center rounded-full text-white/60 transition-colors hover:bg-white/10 hover:text-white"
        >
          <UIcon name="i-lucide-circle-user" class="size-5" />
        </NuxtLink>
        <p class="text-sm text-white/60">{{ t('footer.copyright', { year }) }}</p>
      </div>
    </div>
  </footer>
</template>
