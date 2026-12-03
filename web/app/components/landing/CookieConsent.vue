<script setup>
// Bottom bar asking for consent to Google Analytics. Shown on the public
// site until the visitor chooses; "Povuci saglasnost" on the privacy page
// brings it back. Not rendered at all when no GA ID is configured.
const { t } = useI18n()
const { enabled, choice, init, accept, decline } = useAnalyticsConsent()
onMounted(init)
</script>

<template>
  <Transition name="consent">
    <div
      v-if="enabled && choice === ''"
      role="region"
      :aria-label="t('consent.label')"
      class="fixed inset-x-0 bottom-0 z-50 border-t border-line bg-white/95 shadow-lg backdrop-blur"
    >
      <div class="container-site flex items-center justify-between gap-4 py-3 sm:gap-6">
        <p class="text-sm leading-relaxed text-ink/85">
          {{ t('consent.text') }}
          <NuxtLink to="/politika-privatnosti" class="underline underline-offset-2 hover:text-ink">{{ t('consent.more') }}</NuxtLink>
        </p>
        <div class="flex shrink-0 gap-2">
          <UButton color="neutral" variant="outline" :label="t('consent.decline')" @click="decline" />
          <UButton color="neutral" :label="t('consent.accept')" @click="accept" />
        </div>
      </div>
    </div>
  </Transition>
</template>

<style scoped>
.consent-enter-active, .consent-leave-active { transition: transform 0.25s ease, opacity 0.25s ease; }
.consent-enter-from, .consent-leave-to { transform: translateY(100%); opacity: 0; }
</style>
