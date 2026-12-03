<script setup>
import { CATEGORIES, PRODUCT_TYPES, SYSTEMS } from '~/config/catalog.js'

const { t } = useI18n()
const props = defineProps({
  product: { type: Object, default: null },
  saving: { type: Boolean, default: false },
  // readonly: the saved product is shown, not edited, until "Izmeni" (edit);
  // "Otkaži" (cancel) goes back and drops the changes.
  readonly: { type: Boolean, default: false },
})
const emit = defineEmits(['submit', 'edit', 'cancel'])

function fromProduct(p) {
  return {
    name: p?.name || '',
    slug: p?.slug || '',
    category: p?.category || 'PRODUCT_CATEGORY_LIGHTS',
    system: p?.system || SYSTEMS[0],
    type: p?.type || PRODUCT_TYPES[1],
    model: p?.model || '',
    shortDescription: p?.shortDescription || '',
    images: (p?.images || []).map((img) => ({ path: img.path, alt: img.alt || '' })),
    details: (p?.details || []).map((d) => ({ label: d.label, value: d.value })),
    priceOnRequest: !!p?.priceOnRequest,
    published: !!p?.published,
    featured: !!p?.featured,
    sortPosition: Number(p?.sortPosition || 0),
  }
}

// Fields copied to the other variants on save (family members only).
// Photos are off by default: variants often have their own (e.g. color).
const APPLY_FIELDS = ['name', 'shortDescription', 'details', 'images', 'priceOnRequest']
const apply = reactive({ name: true, shortDescription: true, details: true, images: false, priceOnRequest: false })
const inFamily = computed(() => !!props.product?.familyId)

const form = reactive(fromProduct(props.product))
watch(() => props.product, (p) => Object.assign(form, fromProduct(p)))

const categoryOptions = computed(() => CATEGORIES.map((c) => ({ value: c, label: t(`katalog.categories.${c}`) })))
const systemOptions = computed(() => SYSTEMS.map((c) => ({ value: c, label: t(`admin.products.systems.${c}`) })))
const typeOptions = computed(() => PRODUCT_TYPES.map((c) => ({ value: c, label: t(`admin.products.types.${c}`) })))
// System, type and model build the SKU, so they are fixed once created.
const creating = computed(() => !props.product)
const errors = reactive({})
watch(() => props.readonly, (ro) => {
  if (!ro) return
  Object.assign(form, fromProduct(props.product))
  for (const k of Object.keys(errors)) delete errors[k]
})

function validate() {
  for (const k of Object.keys(errors)) delete errors[k]
  if (!form.name.trim()) errors.name = t('admin.common.error')
  if (form.name.length > 120) errors.name = '≤ 120'
  if (form.shortDescription.length > 300) errors.shortDescription = '≤ 300'
  if (form.slug && !/^[a-z0-9]+(-[a-z0-9]+)*$/.test(form.slug)) errors.slug = 'a-z, 0-9, -'
  if (creating.value && !/^[A-Za-z0-9]{0,16}$/.test(form.model.trim())) errors.model = t('admin.products.modelInvalid')
  return Object.keys(errors).length === 0
}

function submit() {
  if (!validate()) return
  const fields = {
    name: form.name.trim(),
    category: form.category,
    shortDescription: form.shortDescription.trim(),
    images: form.images,
    details: form.details.filter((d) => d.label.trim() && d.value.trim()),
    priceOnRequest: form.priceOnRequest,
    published: form.published,
    featured: form.featured,
    sortPosition: Number(form.sortPosition) || 0,
  }
  if (form.slug.trim()) fields.slug = form.slug.trim()
  if (creating.value) Object.assign(fields, { system: form.system, type: form.type, model: form.model.trim().toUpperCase() })
  emit('submit', fields, inFamily.value ? APPLY_FIELDS.filter((f) => apply[f]) : [])
}

defineExpose({ errors })
</script>

<template>
  <form class="space-y-4" @submit.prevent="submit">
    <!-- Read-only until "Izmeni": a disabled fieldset disables every control
         inside; drag handles are switched off as well. -->
    <fieldset :disabled="readonly" class="min-w-0 space-y-4" :class="{ '[&_[draggable=true]]:pointer-events-none': readonly }">
      <section class="grid gap-4 rounded-lg border border-line bg-white p-4 md:grid-cols-2">
        <UFormField :label="t('admin.products.name')" required :error="errors.name" class="md:col-span-2">
          <UInput v-model="form.name" maxlength="120" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.slug')" :hint="t('admin.products.slugHint')" :error="errors.slug">
          <UInput v-model="form.slug" maxlength="140" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.sku')" :hint="creating ? undefined : t('admin.products.skuFixed')">
          <UInput :model-value="product?.sku || t('admin.products.skuAuto')" disabled class="w-full" :ui="{ base: 'font-mono' }" />
        </UFormField>
        <UFormField :label="t('admin.products.system')" required>
          <USelect v-model="form.system" :items="systemOptions" :disabled="!creating" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.type')" required>
          <USelect v-model="form.type" :items="typeOptions" :disabled="!creating" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.model')" :hint="creating ? t('admin.products.modelHint') : undefined" :error="errors.model">
          <UInput v-model="form.model" maxlength="16" :disabled="!creating" class="w-full" :ui="{ base: 'font-mono uppercase' }" />
        </UFormField>
        <UFormField :label="t('admin.products.category')" required>
          <USelect v-model="form.category" :items="categoryOptions" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.sortPosition')">
          <UInput v-model.number="form.sortPosition" type="number" min="0" class="w-full" />
        </UFormField>
        <UFormField :label="t('admin.products.shortDescription')" :error="errors.shortDescription" :hint="`${form.shortDescription.length}/300`" class="md:col-span-2">
          <UTextarea v-model="form.shortDescription" :rows="3" maxlength="300" class="w-full" />
        </UFormField>
        <div class="flex flex-wrap gap-8 md:col-span-2">
          <USwitch v-model="form.published" :label="t('admin.products.published')" />
          <USwitch v-model="form.priceOnRequest" :label="t('admin.products.priceOnRequest')" />
          <USwitch v-model="form.featured" :label="t('admin.products.featured')" :description="t('admin.products.featuredHint')" />
        </div>
      </section>

      <section class="rounded-lg border border-line bg-white p-4">
        <h2 class="mb-4 font-semibold">{{ t('admin.products.images') }}</h2>
        <ImageListInput v-model="form.images" />
      </section>

      <section class="rounded-lg border border-line bg-white p-4">
        <h2 class="mb-4 font-semibold">{{ t('admin.products.details') }}</h2>
        <DetailListInput v-model="form.details" />
      </section>

      <section v-if="inFamily" class="rounded-lg border border-line bg-white p-4">
        <h2 class="font-semibold">{{ t('admin.variants.applyTitle') }}</h2>
        <p class="mt-1 text-sm text-muted">{{ t('admin.variants.applyHint', { axes: (product.variantAxes || []).join(', ') }) }}</p>
        <div class="mt-3 flex flex-wrap gap-x-6 gap-y-2">
          <UCheckbox v-model="apply.name" :label="t('admin.products.name')" />
          <UCheckbox v-model="apply.shortDescription" :label="t('admin.products.shortDescription')" />
          <UCheckbox v-model="apply.details" :label="t('admin.products.details')" />
          <UCheckbox v-model="apply.images" :label="t('admin.products.images')" />
          <UCheckbox v-model="apply.priceOnRequest" :label="t('admin.products.priceOnRequest')" />
        </div>
      </section>
    </fieldset>

    <!-- Destructive actions left, the main button right (easier to reach). -->
    <div class="flex flex-wrap items-center gap-3">
      <slot name="actions" />
      <div class="ml-auto flex flex-wrap gap-2">
        <UButton v-if="readonly" type="button" color="primary" size="lg" icon="i-lucide-pencil" @click="emit('edit')">{{ t('admin.common.edit') }}</UButton>
        <template v-else>
          <UButton v-if="product" type="button" color="neutral" variant="ghost" size="lg" @click="emit('cancel')">{{ t('admin.common.cancel') }}</UButton>
          <UButton type="submit" color="primary" size="lg" :loading="saving" icon="i-lucide-save">{{ t('admin.common.save') }}</UButton>
        </template>
      </div>
    </div>
  </form>
</template>
