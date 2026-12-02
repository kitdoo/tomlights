import { contacts } from '~/config/site.js'

/**
 * Copies the business email instead of opening a mail app: a toast confirms
 * and `copied` stays true for 2 s (for a check icon). Without clipboard
 * access it falls back to mailto.
 */
export function useCopyEmail() {
  const { t } = useI18n()
  const toast = useToast()
  const copied = ref(false)
  let timer

  async function copyEmail() {
    try {
      await navigator.clipboard.writeText(contacts.email)
    } catch {
      window.location.href = `mailto:${contacts.email}`
      return
    }
    copied.value = true
    toast.add({ title: t('footer.emailCopied'), icon: 'i-lucide-check', duration: 2000 })
    clearTimeout(timer)
    timer = setTimeout(() => { copied.value = false }, 2000)
  }

  return { copied, copyEmail }
}
