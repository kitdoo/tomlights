<script setup>
import { sr_latn as sr } from '@nuxt/ui/locale'

// On the public site notices ("Šifra je kopirana") show at the bottom,
// where they do not cover the header; admin keeps them top-right.
const route = useRoute()
const publicSite = computed(() => !route.path.startsWith('/admin') && !route.path.startsWith('/print'))
</script>

<template>
  <UApp :locale="sr" :toaster="{ position: publicSite ? 'bottom-center' : 'top-right' }">
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
    <InquiryDrawer v-if="publicSite" />
    <CookieConsent v-if="publicSite" />
  </UApp>
</template>
