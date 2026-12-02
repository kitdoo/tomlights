// Product rows of the order inquiry form (components/landing/InquiryForm.vue),
// shared so the catalog cards, the product page and the form's picker can add
// products. A row keeps a snapshot of the product (name, photo, price) for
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
  const { t } = useI18n()
  const toast = useToast()

  const nextId = () => Math.max(0, ...rows.value.map((r) => r.id)) + 1
  const skus = computed(() => new Set(rows.value.map((r) => r.sku.trim()).filter(Boolean)))

  /** Adds a catalog product (see inquiryProduct) unless its SKU is already in; returns its row. */
  function addProduct(product) {
    const existing = rows.value.find((r) => r.sku.trim() === product.sku)
    if (existing) return existing
    const row = { id: nextId(), sku: product.sku, quantity: '', product }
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

  /** Scrolls to the form and focuses `row`'s quantity (else the email field). */
  async function scrollToForm(row) {
    await nextTick()
    const form = document.getElementById(INQUIRY_ANCHOR)
    if (!form) return
    const smooth = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    form.scrollIntoView({ behavior: smooth ? 'smooth' : 'auto', block: 'start' })
    const field = form.querySelector(row ? `[data-qty-row="${row.id}"]` : 'input[type="email"]')
    field?.focus({ preventScroll: true })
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
      actions: [{ label: t('inquiry.goToForm'), color: 'neutral', variant: 'outline', onClick: () => scrollToForm(row) }],
    })
  }

  /** "Zatražite ponudu" on the product page: adds the product and goes to the form. */
  async function requestQuote(product) {
    await scrollToForm(product?.sku ? addProduct(product) : null)
  }

  return { rows, skus, addProduct, addProducts, removeRow, reset, addFromCatalog, requestQuote, scrollToForm }
}
