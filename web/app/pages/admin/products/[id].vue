<script setup>
definePageMeta({ layout: 'admin' })

const UPDATE_MASK = ['name', 'slug', 'category', 'shortDescription', 'images', 'details', 'priceOnRequest', 'published', 'featured', 'sortPosition']

const { t } = useI18n()
const route = useRoute()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()

const product = ref(null)
const saving = ref(false)
// The saved product opens read-only; "Izmeni" unlocks it until saved or cancelled.
const editing = ref(false)
const tab = ref('general')
const tabs = computed(() => [
  { value: 'general', label: t('admin.products.tabs.general'), icon: 'i-lucide-pencil' },
  { value: 'prices', label: t('admin.products.tabs.prices'), icon: 'i-lucide-tag' },
  { value: 'variants', label: t('admin.variants.title'), icon: 'i-lucide-layers' },
])
useHead({ title: () => `${product.value ? productDisplayName(product.value) : t('admin.products.edit')} | ${t('admin.title')}` })

async function load() {
  try {
    product.value = await api(`/api/admin/products/${route.params.id}`)
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
onMounted(load)

// applyFields: fields to copy to the other variants after saving.
async function save(fields, applyFields = []) {
  saving.value = true
  try {
    // A blank slug keeps the current one (it is never cleared).
    const mask = UPDATE_MASK.filter((path) => path !== 'slug' || fields.slug)
    product.value = await api(`/api/admin/products/${route.params.id}`, {
      method: 'PATCH',
      body: { fields, mask, etag: product.value.etag },
    })
    editing.value = false
    toast.add({ title: t('admin.common.saved'), color: 'success' })
    if (product.value.familyId && applyFields.length) {
      const res = await api(`/api/admin/products/${route.params.id}/family`, {
        method: 'POST',
        body: { action: 'apply', fields: applyFields },
      })
      toast.add({ title: t('admin.variants.applied', { n: res.updated }), color: 'success' })
      if (res.failed.length) toast.add({ title: res.failed.map((f) => errorMessage({ data: { error: f.error } })).join('; '), color: 'error' })
    }
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!window.confirm(t('admin.common.confirmDelete'))) return
  try {
    await api(`/api/admin/products/${route.params.id}`, { method: 'DELETE', query: { etag: product.value.etag } })
    toast.add({ title: t('admin.common.deleted'), color: 'success' })
    await navigateTo('/admin/products')
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
</script>

<template>
  <div>
    <UButton to="/admin/products" variant="link" color="neutral" icon="i-lucide-arrow-left" class="px-0">{{ t('admin.common.back') }}</UButton>
    <div v-if="product">
      <h1 class="mb-4 mt-2 text-2xl font-semibold">{{ productDisplayName(product) }}</h1>
      <UTabs v-model="tab" :items="tabs" :content="false" class="mb-4 w-full max-w-xl" />
      <ProductForm v-show="tab === 'general'" :product="product" :saving="saving" :readonly="!editing" @submit="save" @edit="editing = true" @cancel="editing = false">
        <template #actions>
          <UButton color="error" variant="outline" icon="i-lucide-trash-2" @click="remove">{{ t('admin.common.delete') }}</UButton>
        </template>
      </ProductForm>
      <PriceManager v-if="tab === 'prices'" :product="product" />
      <VariantManager v-if="tab === 'variants'" :product="product" @changed="load" />
    </div>
    <p v-else class="mt-6 text-muted">{{ t('admin.common.loading') }}</p>
  </div>
</template>
