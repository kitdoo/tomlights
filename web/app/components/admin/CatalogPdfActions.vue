<script setup>
// Catalog files of the products page: download the showroom price tags
// (Word, every published product with its current price), and generate the
// public catalog PDF (/katalog.pdf) again after catalog or price changes.
// Both are made by the backend.

const { t } = useI18n()
const toast = useToast()
const { api, download } = useAdminApi()
const errorMessage = useErrorMessage()
const generating = ref(false)
const downloading = ref(false)

async function downloadPriceTags() {
  downloading.value = true
  try {
    await download('/api/admin/price-tags.docx')
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    downloading.value = false
  }
}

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
    <UButton color="neutral" variant="outline" icon="i-lucide-file-down" :loading="downloading" @click="downloadPriceTags">
      {{ t('admin.catalogPdf.priceTags') }}
    </UButton>
    <UButton color="neutral" variant="outline" icon="i-lucide-refresh-cw" :loading="generating" @click="regenerate">
      {{ t('admin.catalogPdf.regenerate') }}
    </UButton>
  </div>
</template>
