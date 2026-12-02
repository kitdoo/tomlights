const moneyFormatter = new Intl.NumberFormat('sr-Latn-RS', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const dateFormatter = new Intl.DateTimeFormat('sr-Latn-RS', { timeZone: 'Europe/Belgrade', day: '2-digit', month: '2-digit', year: 'numeric' })
const dateTimeFormatter = new Intl.DateTimeFormat('sr-Latn-RS', {
  timeZone: 'Europe/Belgrade', day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit',
})

/** Amounts on the wire are basis points (amount * 100), as strings (int64). */
export function formatMoney(amount) {
  if (amount === undefined || amount === null || amount === '') return ''
  return `${moneyFormatter.format(Number(amount) / 100)} RSD`
}

/** Plain "1.234,00" for inputs and CSV. */
export function formatAmount(amount) {
  if (amount === undefined || amount === null || amount === '') return ''
  return moneyFormatter.format(Number(amount) / 100)
}

/** Parses "1.234,56", "1234.56" or "1234" into basis points; null if invalid. */
export function parseAmount(input) {
  if (input === undefined || input === null) return null
  let s = String(input).trim().replace(/\s|RSD/gi, '')
  if (!s) return null
  if (s.includes(',')) s = s.replace(/\./g, '').replace(',', '.')
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null
  return Math.round(Number(s) * 100)
}

export function formatDate(unixSeconds) {
  if (!unixSeconds || unixSeconds === '0') return ''
  return dateFormatter.format(new Date(Number(unixSeconds) * 1000))
}

export function formatDateTime(unixSeconds) {
  if (!unixSeconds || unixSeconds === '0') return ''
  return dateTimeFormatter.format(new Date(Number(unixSeconds) * 1000))
}

/** "YYYY-MM-DD" of a unix timestamp in Belgrade time, for <input type="date">. */
export function toDateInput(unixSeconds) {
  const d = unixSeconds ? new Date(Number(unixSeconds) * 1000) : new Date()
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Belgrade' }).format(d)
}

/**
 * A "YYYY-MM-DD" business day as unix seconds at noon UTC: safely inside the
 * Belgrade day, which the backend snaps to its midnight.
 */
export function fromDateInput(value) {
  if (!value) return undefined
  const [y, m, d] = value.split('-').map(Number)
  return Math.floor(Date.UTC(y, m - 1, d, 12) / 1000)
}

/**
 * Period bounds for filtering orderedAt (stored as Belgrade midnight, i.e.
 * 22:00 or 23:00 UTC of the previous day).
 */
export function dayRangeFrom(value) {
  if (!value) return undefined
  const [y, m, d] = value.split('-').map(Number)
  return Math.floor(Date.UTC(y, m - 1, d) / 1000) - 3 * 3600
}
export function dayRangeTo(value) {
  if (!value) return undefined
  const [y, m, d] = value.split('-').map(Number)
  return Math.floor(Date.UTC(y, m - 1, d) / 1000)
}

/** <input type="datetime-local"> value (browser local time) -> unix seconds. */
export function fromDateTimeInput(value) {
  if (!value) return undefined
  return Math.floor(new Date(value).getTime() / 1000)
}

export function useFormat() {
  return { formatMoney, formatAmount, parseAmount, formatDate, formatDateTime }
}
