// Product rows of the order inquiry form (components/landing/InquiryForm.vue),
// shared so the catalog cards, the product page and the form's picker can add
// products. The form lives in a drawer (InquiryDrawer.vue) opened from the
// envelope in the header (InquiryButton.vue). A row keeps a snapshot of the product (name, photo, price) for
// display; only its SKU and quantity are sent.
import { assets } from '~/config/site.js'

export const INQUIRY_ANCHOR = 'upit'

/**
 * What a form row shows for a catalog product: `member` is the product or
 * family variant, `parent` its family's catalog item (the member itself for a
 * standalone product). Price fields are the same as the catalog card's.
 */
export function inquiryProduct(member, parent = member) {
  const label = parent !== member ? variantLabel(parent, member) : ''
  return {
    id: member.id,
    sku: member.sku,
    name: [parent.name, label].filter(Boolean).join(' · '),
    image: member.images?.[0]?.path || parent.images?.[0]?.path || assets.productPlaceholder,
    priceOnRequest: member.priceOnRequest,
    priceAmount: member.priceAmount,
    oldPriceAmount: member.oldPriceAmount,
    discountPercentage: member.discountPercentage,
    lowestPrice30dAmount: member.lowestPrice30dAmount,
  }
}

export function useInquiry() {
  const rows = useState('inquiry-rows', () => [])
  const open = useState('inquiry-open', () => false)
  const { t } = useI18n()
  const toast = useToast()

  const nextId = () => Math.max(0, ...rows.value.map((r) => r.id)) + 1
  const skus = computed(() => new Set(rows.value.map((r) => r.sku.trim()).filter(Boolean)))

  /** Adds a catalog product (see inquiryProduct) unless its SKU is already in; returns its row. */
  function addProduct(product) {
    const existing = rows.value.find((r) => r.sku.trim() === product.sku)
    if (existing) return existing
    const row = { id: nextId(), sku: product.sku, quantity: 1, product }
    rows.value.push(row)
    return row
  }

  function addProducts(products) {
    return products.map(addProduct)
  }

  function removeRow(id) {
    rows.value = rows.value.filter((r) => r.id !== id)
  }

  function reset() {
    rows.value = []
  }

  /** Focuses `row`'s quantity in the open form (else the email field). */
  function focusRow(row) {
    const form = document.getElementById(INQUIRY_ANCHOR)
    const el = form?.querySelector(row ? `[data-qty-row="${row.id}"]` : 'input[type="email"]')
    // The quantity is a number field: the attribute may sit on its wrapper.
    const field = el && el.tagName !== 'INPUT' ? el.querySelector('input') : el
    field?.focus()
    field?.select?.()
  }

  /** Opens the drawer with the form; focuses `row`'s quantity once it is in. */
  function openForm(row) {
    open.value = true
    // After the drawer's slide-in (Nuxt UI moves focus into it first).
    setTimeout(() => focusRow(row), 350)
  }

  /** Catalog card "+": adds the product and says so, with a link to the form. */
  function addFromCatalog(product) {
    const known = skus.value.has(product.sku)
    const row = addProduct(product)
    toast.add({
      title: t(known ? 'inquiry.alreadyAdded' : 'inquiry.added'),
      description: product.name,
      icon: 'i-lucide-check',
      duration: 3000,
      actions: [{ label: t('inquiry.goToForm'), color: 'neutral', variant: 'outline', onClick: () => openForm(row) }],
    })
  }

  /** "Dodaj u upit" on the product page: adds the product and opens the form. */
  function requestQuote(product) {
    openForm(product?.sku ? addProduct(product) : null)
  }

  return { rows, open, skus, addProduct, addProducts, removeRow, reset, addFromCatalog, requestQuote, openForm, focusRow }
}
