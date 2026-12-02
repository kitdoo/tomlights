<script setup>
const MAX_IMAGES = 10
const MAX_BYTES = 5 * 1024 * 1024
const TYPES = ['image/jpeg', 'image/png', 'image/webp']

const { t } = useI18n()
const toast = useToast()
const errorMessage = useErrorMessage()
const images = defineModel({ type: Array, default: () => [] }) // [{ path, alt }]
const uploading = ref(false)
const input = ref(null)
const dragIndex = ref(-1)

async function onFiles(e) {
  const files = [...(e.target.files || [])]
  e.target.value = ''
  for (const file of files) {
    if (images.value.length >= MAX_IMAGES) {
      toast.add({ title: t('admin.products.tooManyImages'), color: 'warning' })
      break
    }
    if (!TYPES.includes(file.type)) {
      toast.add({ title: `${file.name}: ${t('admin.products.fileType')}`, color: 'error' })
      continue
    }
    if (file.size > MAX_BYTES) {
      toast.add({ title: `${file.name}: ${t('admin.products.fileTooLarge')}`, color: 'error' })
      continue
    }
    uploading.value = true
    try {
      const form = new FormData()
      form.append('file', file)
      const res = await $fetch('/api/admin/uploads', { method: 'POST', body: form })
      images.value = [...images.value, { path: res.path, alt: '' }]
    } catch (err) {
      toast.add({ title: `${file.name}: ${errorMessage(err)}`, color: 'error' })
    } finally {
      uploading.value = false
    }
  }
}

function remove(i) {
  images.value = images.value.filter((_, j) => j !== i)
}
function move(from, to) {
  if (to < 0 || to >= images.value.length) return
  const list = [...images.value]
  const [img] = list.splice(from, 1)
  list.splice(to, 0, img)
  images.value = list
}
function setAlt(i, alt) {
  images.value = images.value.map((img, j) => (j === i ? { ...img, alt } : img))
}
function onDrop(i) {
  if (dragIndex.value >= 0) move(dragIndex.value, i)
  dragIndex.value = -1
}
</script>

<template>
  <div>
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <div
        v-for="(img, i) in images"
        :key="img.path"
        class="rounded-lg border bg-white p-2"
        :class="i === 0 ? 'border-butter-400 ring-1 ring-butter-400' : 'border-line'"
        draggable="true"
        @dragstart="dragIndex = i"
        @dragover.prevent
        @drop="onDrop(i)"
      >
        <img :src="img.path" alt="" class="aspect-square w-full cursor-grab rounded-md object-cover" />
        <UInput :model-value="img.alt" size="sm" class="mt-2 w-full" :placeholder="t('admin.products.imageAlt')" @update:model-value="setAlt(i, $event)" />
        <div class="mt-2 flex items-center justify-between">
          <div class="flex gap-1">
            <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-arrow-left" :disabled="i === 0" :aria-label="t('admin.products.moveUp')" @click="move(i, i - 1)" />
            <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-arrow-right" :disabled="i === images.length - 1" :aria-label="t('admin.products.moveDown')" @click="move(i, i + 1)" />
          </div>
          <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" :aria-label="t('admin.common.delete')" @click="remove(i)" />
        </div>
      </div>
    </div>
    <input ref="input" type="file" accept="image/jpeg,image/png,image/webp" multiple class="hidden" @change="onFiles" />
    <UButton
      class="mt-3"
      color="neutral"
      variant="outline"
      icon="i-lucide-upload"
      :loading="uploading"
      :disabled="images.length >= MAX_IMAGES"
      @click="input.click()"
    >
      {{ uploading ? t('admin.products.uploading') : t('admin.products.upload') }}
    </UButton>
    <p class="mt-2 text-xs text-muted">{{ t('admin.products.imagesHint') }}</p>
  </div>
</template>
