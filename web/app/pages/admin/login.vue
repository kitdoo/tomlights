<script setup>
definePageMeta({ layout: false })

const { t } = useI18n()
const route = useRoute()
useHead({ title: () => `${t('admin.login.title')} | ${t('admin.title')}`, meta: [{ name: 'robots', content: 'noindex' }] })

const form = reactive({ username: '', password: '' })
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await $fetch('/api/admin/login', { method: 'POST', body: form })
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/admin') ? route.query.redirect : '/admin/products'
    await navigateTo(redirect, { external: true })
  } catch (err) {
    const status = err?.response?.status
    error.value = status === 429 ? t('admin.login.tooMany') : status === 401 ? t('admin.login.invalid') : t('admin.common.error')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-ink px-4">
    <form class="w-full max-w-sm space-y-5 rounded-lg bg-white p-8" @submit.prevent="submit">
      <div>
        <p class="text-lg font-bold">TOM <span class="font-light">lights</span></p>
        <h1 class="mt-1 text-2xl font-semibold">{{ t('admin.login.title') }}</h1>
      </div>
      <UFormField :label="t('admin.login.username')" name="username">
        <UInput v-model="form.username" autocomplete="username" required class="w-full" autofocus />
      </UFormField>
      <UFormField :label="t('admin.login.password')" name="password">
        <UInput v-model="form.password" type="password" autocomplete="current-password" required class="w-full" />
      </UFormField>
      <p v-if="error" class="text-sm text-red-600" role="alert">{{ error }}</p>
      <UButton type="submit" color="primary" block size="lg" :loading="loading">{{ t('admin.login.submit') }}</UButton>
    </form>
  </div>
</template>
