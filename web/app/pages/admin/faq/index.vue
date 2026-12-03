<script setup>
// Frequently asked questions: the internal answer base for consulting
// customers by mail, phone or Instagram (not shown on the site). Drag rows (or use the arrows) to rank them; the search keeps the
// questions containing all its words (case and š/č/ž ignored, on the
// backend). New and edited questions open in a dialog.
definePageMeta({ layout: 'admin' })

const { t } = useI18n()
const toast = useToast()
const { api } = useAdminApi()
const errorMessage = useErrorMessage()
useHead({ title: () => `${t('admin.faq.title')} | ${t('admin.title')}` })

const filters = reactive({ q: '' })
const items = ref([])
const total = ref(0)
const loading = ref(false)

const canReorder = computed(() => !filters.q.trim())

async function load() {
  loading.value = true
  try {
    const res = await api('/api/admin/faq', {
      query: { q: filters.q.trim() || undefined },
    })
    items.value = res.items
    total.value = res.total
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    loading.value = false
  }
}

let searchTimer
watch(() => filters.q, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 300)
})
onMounted(load)

// Ranking: after a move rows are renumbered 10, 20, 30… and every question
// whose position changed is saved.
const dragIndex = ref(-1)
const saving = ref(false)
function onDrop(i) {
  if (dragIndex.value < 0 || dragIndex.value === i) return
  move(dragIndex.value, i)
  dragIndex.value = -1
}
async function move(from, to) {
  if (!canReorder.value || saving.value || to < 0 || to >= items.value.length) return
  const list = [...items.value]
  const [row] = list.splice(from, 1)
  list.splice(to, 0, row)
  items.value = list
  saving.value = true
  try {
    for (const [i, f] of items.value.entries()) {
      const position = (i + 1) * 10
      if (f.sortPosition === position) continue
      items.value[i] = await api(`/api/admin/faq/${f.id}`, {
        method: 'PATCH',
        body: { fields: { sortPosition: position }, mask: ['sortPosition'], etag: f.etag },
      })
    }
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
    await load()
  } finally {
    saving.value = false
  }
}

// Create / edit dialog. A new question goes to the end of the list.
const editing = ref(null) // null = closed; {} = new; a FAQ = edit
const form = reactive({ question: '', answer: '' })
const dialogOpen = computed({ get: () => editing.value !== null, set: (v) => { if (!v) editing.value = null } })
function openEditor(f = {}) {
  Object.assign(form, { question: f.question || '', answer: f.answer || '' })
  editing.value = f
}
async function save() {
  const fields = { question: form.question.trim(), answer: form.answer.trim() }
  if (!fields.question || !fields.answer) return
  saving.value = true
  try {
    if (editing.value.id) {
      await api(`/api/admin/faq/${editing.value.id}`, {
        method: 'PATCH',
        body: { fields, mask: ['question', 'answer'], etag: editing.value.etag },
      })
    } else {
      const last = items.value.reduce((n, f) => Math.max(n, f.sortPosition || 0), 0)
      await api('/api/admin/faq', { method: 'POST', body: { ...fields, sortPosition: last + 10 } })
    }
    toast.add({ title: t('admin.common.saved'), color: 'success' })
    editing.value = null
    await load()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  } finally {
    saving.value = false
  }
}
// Copy an answer to paste it to a customer (mail, Instagram); the button
// shows a check for 2 s.
const copiedId = ref('')
let copiedTimer
async function copyAnswer(f) {
  try {
    await navigator.clipboard.writeText(f.answer)
  } catch {
    toast.add({ title: t('admin.faq.copyFailed'), color: 'error' })
    return
  }
  copiedId.value = f.id
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => { copiedId.value = '' }, 2000)
}

async function remove(f) {
  if (!window.confirm(t('admin.faq.confirmDelete', { question: f.question }))) return
  try {
    await api(`/api/admin/faq/${f.id}`, { method: 'DELETE', query: { etag: f.etag } })
    toast.add({ title: t('admin.common.deleted'), color: 'success' })
    await load()
  } catch (err) {
    toast.add({ title: errorMessage(err), color: 'error' })
  }
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold">{{ t('admin.faq.title') }} <span class="text-base font-normal text-muted">({{ total }})</span></h1>
      <UButton color="primary" icon="i-lucide-plus" @click="openEditor()">{{ t('admin.faq.new') }}</UButton>
    </div>

    <UInput v-model="filters.q" icon="i-lucide-search" :placeholder="t('admin.faq.searchPlaceholder')" class="mt-4 w-full" />
    <p class="mt-2 text-xs text-muted">{{ canReorder ? t('admin.faq.dragHint') : t('admin.faq.dragDisabled') }}</p>

    <ul class="mt-3 grid gap-3 lg:grid-cols-2">
      <li
        v-for="(f, i) in items"
        :key="f.id"
        class="flex flex-col rounded-lg border border-line bg-white p-4"
        :class="{ 'opacity-50': dragIndex === i }"
        :draggable="canReorder && !saving"
        @dragstart="dragIndex = i"
        @dragover.prevent
        @drop="onDrop(i)"
        @dragend="dragIndex = -1"
      >
        <div class="flex flex-1 items-start gap-3">
          <div v-if="canReorder" class="flex flex-col items-center">
            <button type="button" class="text-muted hover:text-ink disabled:opacity-30" :disabled="i === 0 || saving" :aria-label="t('admin.products.moveUp')" @click="move(i, i - 1)">
              <UIcon name="i-lucide-chevron-up" class="size-4" />
            </button>
            <UIcon name="i-lucide-grip-vertical" class="size-4 cursor-grab text-muted" />
            <button type="button" class="text-muted hover:text-ink disabled:opacity-30" :disabled="i === items.length - 1 || saving" :aria-label="t('admin.products.moveDown')" @click="move(i, i + 1)">
              <UIcon name="i-lucide-chevron-down" class="size-4" />
            </button>
          </div>
          <div class="min-w-0 flex-1">
            <button type="button" class="text-left font-semibold hover:underline" @click="openEditor(f)">{{ f.question }}</button>
            <p class="mt-2 whitespace-pre-line text-sm leading-relaxed text-muted">{{ f.answer }}</p>
          </div>
          <div class="flex shrink-0 flex-col gap-1">
            <UButton color="neutral" variant="ghost" icon="i-lucide-pencil" :aria-label="t('admin.common.edit')" @click="openEditor(f)" />
            <UButton color="neutral" variant="ghost" icon="i-lucide-trash-2" :aria-label="t('admin.common.delete')" @click="remove(f)" />
          </div>
        </div>
        <div class="mt-4 flex justify-end border-t border-line pt-3">
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            :icon="copiedId === f.id ? 'i-lucide-check' : 'i-lucide-copy'"
            @click="copyAnswer(f)"
          >
            {{ copiedId === f.id ? t('admin.faq.copied') : t('admin.faq.copy') }}
          </UButton>
        </div>
      </li>
      <li v-if="!loading && !items.length" class="rounded-lg border border-line bg-white px-3 py-10 text-center text-muted lg:col-span-2">{{ t('admin.common.empty') }}</li>
    </ul>

    <UModal v-model:open="dialogOpen" :title="editing?.id ? t('admin.faq.edit') : t('admin.faq.new')">
      <template #body>
        <form id="faq-form" class="space-y-4" @submit.prevent="save">
          <UFormField :label="t('admin.faq.question')" required :hint="`${form.question.length}/300`">
            <UInput v-model="form.question" maxlength="300" class="w-full" autofocus />
          </UFormField>
          <UFormField :label="t('admin.faq.answer')" required :help="t('admin.faq.answerHint')" :hint="`${form.answer.length}/4000`">
            <UTextarea v-model="form.answer" :rows="8" maxlength="4000" class="w-full" />
          </UFormField>
        </form>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" @click="editing = null">{{ t('admin.common.cancel') }}</UButton>
          <UButton type="submit" form="faq-form" color="primary" :loading="saving" :disabled="!form.question.trim() || !form.answer.trim()">{{ t('admin.common.save') }}</UButton>
        </div>
      </template>
    </UModal>
  </div>
</template>
