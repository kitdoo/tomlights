<script setup>
// "Politika privatnosti": what personal data the site collects (the inquiry
// form, server logs), why, who processes it and the visitor's rights under
// the Serbian personal data protection law (ZZPL).
import { contacts } from '~/config/site.js'

const { t, tm, rt } = useI18n()
const config = useRuntimeConfig()
const requestURL = useRequestURL()
const canonical = computed(() => new URL('/politika-privatnosti', config.public.siteUrl || requestURL.origin).toString())

useSeoMeta({
  title: () => `${t('privacy.metaTitle')} | TOM lights`,
  description: () => t('privacy.metaDescription'),
  ogTitle: () => t('privacy.metaTitle'),
  ogDescription: () => t('privacy.metaDescription'),
})
useHead({ link: [{ rel: 'canonical', href: canonical }] })

const params = { company: contacts.company, address: contacts.address, email: contacts.email, website: contacts.website }
const sections = computed(() => tm('privacy.sections').map((s) => ({
  title: rt(s.title),
  paragraphs: (s.paragraphs || []).map((p) => rt(p, params)),
  items: (s.items || []).map((i) => ({ term: rt(i.term), text: rt(i.text, params) })),
  // The section that has it ("Analitika") gets the withdraw-consent button.
  button: s.button ? rt(s.button) : '',
})))

// Withdrawing the analytics consent: deletes the GA cookies, reloads and
// the consent banner asks again. Only active once consent was given.
const analytics = useAnalyticsConsent()
onMounted(analytics.init)
</script>

<template>
  <div>
    <PageHeader />
    <main class="bg-white">
      <div class="container-site">
        <article class="mx-auto max-w-3xl py-10 lg:py-16">
          <h1 class="text-section">{{ t('privacy.title') }}</h1>
          <p class="mt-2 text-sm text-muted">{{ t('privacy.updated') }}</p>
          <p class="mt-5 text-lg leading-relaxed text-muted">{{ t('privacy.lead', params) }}</p>

          <section v-for="s in sections" :key="s.title" class="mt-10">
            <h2 class="text-2xl font-semibold">{{ s.title }}</h2>
            <p v-for="(p, i) in s.paragraphs" :key="i" class="mt-4 leading-relaxed text-ink/85">{{ p }}</p>
            <dl v-if="s.items.length" class="mt-5 divide-y divide-line border-y border-line">
              <div v-for="item in s.items" :key="item.term" class="grid gap-1 py-4 sm:grid-cols-[10rem_1fr] sm:gap-6">
                <dt class="font-semibold">{{ item.term }}</dt>
                <dd class="leading-relaxed text-ink/85">{{ item.text }}</dd>
              </div>
            </dl>
            <UButton
              v-if="s.button && analytics.enabled"
              class="mt-5"
              color="neutral"
              variant="outline"
              :label="s.button"
              :disabled="analytics.choice.value !== 'granted'"
              @click="analytics.reset"
            />
          </section>
        </article>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
