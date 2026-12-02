<script setup>
// Serbian error page (replaces Nuxt's English default).
import { sr_latn as sr } from '@nuxt/ui/locale'

const props = defineProps({ error: { type: Object, required: true } })
const { t } = useI18n()
const notFound = computed(() => props.error?.statusCode === 404)
useHead({ title: () => `${notFound.value ? t('error.notFoundTitle') : t('error.title')} | TOM lights` })
</script>

<template>
  <UApp :locale="sr">
    <div class="flex min-h-screen flex-col">
      <PageHeader />
      <main class="container-site flex flex-1 flex-col items-center justify-center py-16 text-center">
        <p class="text-sm font-medium uppercase tracking-wide text-muted">{{ error.statusCode }}</p>
        <h1 class="text-section mt-2">{{ notFound ? t('error.notFoundTitle') : t('error.title') }}</h1>
        <p class="mt-4 max-w-md text-lg text-muted">{{ notFound ? t('error.notFoundText') : t('error.text') }}</p>
        <UButton class="mt-8" color="neutral" size="lg" @click="clearError({ redirect: '/' })">{{ t('error.home') }}</UButton>
      </main>
    </div>
  </UApp>
</template>
