<script setup>
// The printed catalog with prices (/katalog.pdf, made by the backend):
// open the current file, or generate it again after catalog or price changes.
import { assets } from '~/config/site.js'

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
const generating = ref(false)

async function regenerate() {
  generating.value = true
  try {
    const res = await api('/api/admin/catalog-pdf', { method: 'POST' })
    toast.add({ title: t('admin.catalogPdf.done', { pages: res.pages }), color: 'success' })
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    generating.value = false
  }
}
</script>

<template>
  <div class="flex flex-wrap gap-2">
    <UButton :to="assets.catalogPdf" external target="_blank" color="neutral" variant="outline" icon="i-lucide-file-text">
      {{ t('admin.catalogPdf.open') }}
    </UButton>
    <UButton color="neutral" variant="outline" icon="i-lucide-refresh-cw" :loading="generating" @click="regenerate">
      {{ t('admin.catalogPdf.regenerate') }}
    </UButton>
  </div>
</template>
