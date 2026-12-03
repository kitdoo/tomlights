<script setup>
definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const route = useRoute()
const toast = useToast()
const { api, download } = useAdminApi()
const errorMessage = useErrorMessage()

const order = ref(null)
const saving = ref(false)
const toggling = ref(false)
const printing = ref(false)
// The saved order opens read-only; "Izmeni" unlocks it until saved or cancelled.
const editing = ref(false)
const finished = computed(() => order.value?.status === 'ORDER_STATUS_FINISHED')
useHead({ title: () => `${order.value?.number || t('admin.orders.title')} | ${t('admin.title')}` })

async function load() {
  try {
    order.value = await api(`/api/admin/orders/${route.params.id}`)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
onMounted(load)

async function patch(fields, mask) {
  order.value = await api(`/api/admin/orders/${route.params.id}`, {
    method: 'PATCH',
    body: { fields, mask, etag: order.value.etag },
  })
}

async function save(fields) {
  saving.value = true
  try {
    await patch(fields, ['orderedAt', 'customer', 'note', 'items'])
    editing.value = false
    toast.add({ title: t('admin.common.saved'), color: 'success' })
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}

async function toggleStatus() {
  toggling.value = true
  try {
    await patch({ status: finished.value ? 'ORDER_STATUS_CREATED' : 'ORDER_STATUS_FINISHED' }, ['status'])
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    toggling.value = false
  }
}

// Warranty card (Word) with the order's products, date and customer, to
// print and hand over with the goods.
async function downloadWarranty() {
  printing.value = true
  try {
    await download(`/api/admin/orders/${route.params.id}/warranty.docx`)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    printing.value = false
  }
}

async function remove() {
  if (!window.confirm(t('admin.common.confirmDelete'))) return
  try {
    await api(`/api/admin/orders/${route.params.id}`, { method: 'DELETE', query: { etag: order.value.etag } })
    toast.add({ title: t('admin.common.deleted'), color: 'success' })
    await navigateTo('/admin/orders')
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
</script>

<template>
  <div>
    <UButton to="/admin/orders" variant="link" color="neutral" icon="i-lucide-arrow-left" class="px-0">{{ t('admin.common.back') }}</UButton>
    <div v-if="order">
      <div class="mb-4 mt-1 flex flex-wrap items-center gap-3">
        <h1 class="text-2xl font-semibold">{{ t('admin.orders.edit', { number: order.number }) }}</h1>
        <UBadge :color="finished ? 'success' : 'neutral'" variant="subtle" size="lg">{{ t(`admin.orders.statuses.${order.status}`) }}</UBadge>
        <span v-if="finished && order.finishedAt" class="text-sm text-muted">{{ formatDateTime(order.finishedAt) }}</span>
        <UButton class="ml-auto" color="neutral" variant="outline" icon="i-lucide-file-text" :loading="printing" @click="downloadWarranty">
          {{ t('admin.orders.warranty') }}
        </UButton>
        <UButton :color="finished ? 'neutral' : 'primary'" :variant="finished ? 'outline' : 'solid'" :loading="toggling" :disabled="editing" :icon="finished ? 'i-lucide-undo-2' : 'i-lucide-check'" @click="toggleStatus">
          {{ finished ? t('admin.orders.markCreated') : t('admin.orders.markFinished') }}
        </UButton>
      </div>
      <OrderForm :order="order" :saving="saving" :readonly="!editing" @submit="save" @edit="editing = true" @cancel="editing = false">
        <template #actions>
          <UButton color="error" variant="outline" icon="i-lucide-trash-2" @click="remove">{{ t('admin.common.delete') }}</UButton>
        </template>
      </OrderForm>
    </div>
    <p v-else class="mt-6 text-muted">{{ t('admin.common.loading') }}</p>
  </div>
</template>
