<script setup>
definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
useHead({ title: () => `${t('admin.products.new')} | ${t('admin.title')}` })

const saving = ref(false)

async function create(fields) {
  saving.value = true
  try {
    const p = await api('/api/admin/products', { method: 'POST', body: { fields } })
    toast.add({ title: t('admin.common.saved'), color: 'success' })
    await navigateTo(`/admin/products/${p.id}`)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <UButton to="/admin/products" variant="link" color="neutral" icon="i-lucide-arrow-left" class="px-0">{{ t('admin.common.back') }}</UButton>
    <h1 class="mb-4 mt-1 text-2xl font-semibold">{{ t('admin.products.new') }}</h1>
    <ProductForm :saving="saving" @submit="create" />
  </div>
</template>
