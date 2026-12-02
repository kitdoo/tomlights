<script setup>
definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
useHead({ title: () => `${t('admin.orders.new')} | ${t('admin.title')}` })

const saving = ref(false)

async function create(fields) {
  saving.value = true
  try {
    const o = await api('/api/admin/orders', { method: 'POST', body: { fields } })
    toast.add({ title: t('admin.common.saved'), color: 'success' })
    await navigateTo(`/admin/orders/${o.id}`)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <UButton to="/admin/orders" variant="link" color="neutral" icon="i-lucide-arrow-left" class="px-0">{{ t('admin.common.back') }}</UButton>
    <h1 class="mb-4 mt-1 text-2xl font-semibold">{{ t('admin.orders.new') }}</h1>
    <OrderForm :saving="saving" @submit="create" />
  </div>
</template>
