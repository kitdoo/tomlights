// GET /api/admin/orders.csv?from=&to=&status=&q= — the filtered list, all pages.
const MAX_PAGES = 200
const STATUS_LABELS = { ORDER_STATUS_CREATED: 'Kreirana', ORDER_STATUS_FINISHED: 'Završena' }

const amount = (v) => (Number(v || 0) / 100).toFixed(2).replace('.', ',')
const day = (unix) => new Intl.DateTimeFormat('sr-Latn-RS', { timeZone: 'Europe/Belgrade', day: '2-digit', month: '2-digit', year: 'numeric' })
  .format(new Date(Number(unix) * 1000))

// Semicolon-separated (Excel in sr-Latn uses comma decimals); quotes doubled.
// Text starting with = + - @ (or tab/CR) is prefixed with ' so Excel shows it
// instead of running it as a formula; numbers go out as they are.
function csvRow(cells) {
  return cells.map((c) => {
    let s = String(c ?? '')
    if (typeof c === 'string' && /^[=+\-@\t\r]/.test(s)) s = `'${s}`
    return /[";\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
  }).join(';')
}

export default defineEventHandler(async (event) => {
  const q = getQuery(event)
  const filter = orderListFilter(q)
  const rows = [csvRow(['Datum', 'Broj', 'Status', 'Kupac', 'Stavki', 'Ukupno (RSD)', 'Napomena', 'Proizvodi'])]
  let cursor
  let sum = '0'
  for (let page = 0; page < MAX_PAGES; page++) {
    const res = await adminCall(event, ordersClient(), 'List', {
      sort: orderListSort,
      pagination: { limit: 500, cursor },
      filter,
    })
    sum = res.sumTotalAmount || sum
    for (const o of res.items || []) {
      const items = o.items || []
      rows.push(csvRow([
        day(o.orderedAt),
        o.number,
        STATUS_LABELS[o.status] || o.status,
        o.customer,
        items.reduce((n, it) => n + Number(it.quantity || 0), 0),
        amount(o.totalAmount),
        o.note,
        items.map((it) => `${it.productName} x${it.quantity}`).join(', '),
      ]))
    }
    cursor = res.nextCursor
    if (!cursor) break
  }
  rows.push(csvRow(['', '', '', '', 'Zbir', amount(sum), '', '']))

  setResponseHeader(event, 'content-type', 'text/csv; charset=utf-8')
  setResponseHeader(event, 'content-disposition', `attachment; filename="prodaja-${new Date().toISOString().slice(0, 10)}.csv"`)
  // BOM so Excel opens UTF-8 (š, č, ž, đ) correctly.
  return `﻿${rows.join('\r\n')}\r\n`
})
