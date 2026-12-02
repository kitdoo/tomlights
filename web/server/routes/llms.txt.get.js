// GET /llms.txt — the site in Markdown for AI agents and assistants
// (https://llmstxt.org): what TOM lights sells, how ordering works, links to
// the pages and documents, and the full current catalog with prices. Texts
// come from the same locale file as the site, so they stay in sync.
// If the catalog is unreachable the file is served without it.
import sr from '~~/i18n/locales/sr.json'
import { assets, contacts } from '~/config/site.js'
import { CATEGORIES } from '~/config/catalog.js'
import { formatMoney } from '~/composables/useFormat.js'

function price(p) {
  if (p.priceOnRequest || !p.priceAmount) return sr.katalog.priceOnRequest.toLowerCase()
  if (p.discountPercentage && p.oldPriceAmount) {
    return `${formatMoney(p.priceAmount)} (−${p.discountPercentage}%, ranije ${formatMoney(p.oldPriceAmount)})`
  }
  return formatMoney(p.priceAmount)
}

const detailsLine = (details) => details.map((d) => `${d.label}: ${d.value}`).join('; ')

function productBlock(item, abs) {
  const lines = [`#### [${item.name}](${abs(`/proizvodi/${item.slug}`)})`]
  if (item.shortDescription) lines.push('', item.shortDescription)
  const axes = item.variantAxes || []
  if (!item.variants?.length) {
    // A single product: all its details and the price.
    if (item.details?.length) lines.push('', detailsLine(item.details))
    lines.push('', `Cena: ${price(item)}`)
    return lines.join('\n')
  }
  // Variant families: shared details once, then one line per variant with
  // the values that tell it apart and its price.
  const shared = (item.details || []).filter((d) => !axes.includes(d.label))
  if (shared.length) lines.push('', detailsLine(shared))
  lines.push('')
  for (const v of item.variants) {
    const values = axes.map((axis) => v.details?.find((d) => d.label === axis)?.value).filter(Boolean)
    const label = values.length ? values.join(' · ') : v.name
    lines.push(`- ${label}${v.sku ? ` (šifra ${v.sku})` : ''} — ${price(v)}`)
  }
  return lines.join('\n')
}

async function catalogSection(abs) {
  let items
  try {
    items = await listAllCatalogItems()
  } catch (err) {
    console.error('[llms.txt] catalog unavailable:', err.message)
    return ''
  }
  if (!items.length) return ''
  const groups = CATEGORIES
    .map((c) => ({ title: sr.katalog.categories[c], items: items.filter((i) => i.category === c) }))
    .filter((g) => g.items.length)
  const month = new Intl.DateTimeFormat('sr-Latn-RS', { timeZone: 'Europe/Belgrade', month: 'long', year: 'numeric' }).format(new Date())
  return [
    `## Katalog i cene (${month})`,
    '',
    'Cene su u dinarima (RSD). Za proizvode sa cenom na upit i za ponudu za ceo prostor javite se (kontakt je iznad).',
    ...groups.flatMap((g) => ['', `### ${g.title}`, '', g.items.map((i) => productBlock(i, abs)).join('\n\n')]),
  ].join('\n')
}

export default defineEventHandler(async (event) => {
  const origin = siteOrigin(event)
  const abs = (path) => new URL(path, origin).toString()
  const adv = sr.advantages.items

  const text = [
    `# ${contacts.brand}`,
    '',
    `> ${sr.meta.description}`,
    '',
    `${contacts.brand} (${contacts.company}, Novi Sad, Srbija) prodaje magnetnu šinsku rasvetu: šine, pametne LED svetiljke, napajanja i kontrolne blokove. Isporuka kurirskom službom širom Srbije. Jezik sajta: srpski (latinica).`,
    '',
    sr.sistem.text,
    '',
    `- ${adv.smart.fact}: ${adv.smart.text}`,
    `- ${adv.custom.fact}: ${adv.custom.text}`,
    `- Garancija ${adv.safe.fact}: ${adv.safe.text}`,
    '',
    '## Stranice',
    '',
    `- [Početna i katalog](${abs('/')}): ponuda proizvoda sa cenama i načinom naručivanja; svaki proizvod ima svoju stranicu sa svim karakteristikama (/proizvodi/…)`,
    `- [${sr.about.title}](${abs('/o-sistemu')}): ${sr.about.metaDescription}`,
    `- [${sr.privacy.title}](${abs('/politika-privatnosti')}): ${sr.privacy.metaDescription}`,
    `- [Katalog sa cenovnikom (PDF)](${abs(assets.catalogPdf)}): katalog tekućeg meseca sa cenama`,
    '',
    `## ${sr.order.heading}`,
    '',
    sr.order.lead,
    '',
    ...sr.order.steps.map((s, i) => `${i + 1}. **${s.title}** — ${s.text}`),
    '',
    '## Kontakt',
    '',
    `- Telefon: ${contacts.phone}`,
    `- Email: ${contacts.email}`,
    `- Instagram: ${contacts.instagramUrl}`,
    `- Adresa: ${contacts.address}`,
    '',
    await catalogSection(abs),
    '',
  ].join('\n')

  setResponseHeaders(event, {
    'content-type': 'text/plain; charset=utf-8',
    'cache-control': 'public, max-age=3600',
  })
  return text
})
