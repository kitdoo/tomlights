// Report period of the admin: a month of a year (month 'all' = the whole
// year) or, when custom, any from–to range of days. Days are "YYYY-MM-DD"
// business days in Belgrade.

export const ALL_MONTHS = 'all'
/** The first year the shop has orders; the year picker starts here. */
export const FIRST_ORDER_YEAR = 2026

const pad = (n) => String(n).padStart(2, '0')

/** Today in Belgrade as { year, month } (month 1–12). */
function belgradeToday() {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Belgrade', year: 'numeric', month: 'numeric' })
    .formatToParts(new Date())
  const get = (type) => Number(parts.find((p) => p.type === type).value)
  return { year: get('year'), month: get('month') }
}

/** The default period: the current month. */
export function defaultPeriod() {
  const { year, month } = belgradeToday()
  return { year, month, custom: false, from: '', to: '' }
}

/** Years to pick from, newest first. */
export function periodYears() {
  const { year } = belgradeToday()
  const out = []
  for (let y = year; y >= Math.min(FIRST_ORDER_YEAR, year); y--) out.push(y)
  return out
}

/** First and last day of a month, or of the year when month is ALL_MONTHS. */
function monthDays(year, month) {
  if (month === ALL_MONTHS) return { from: `${year}-01-01`, to: `${year}-12-31` }
  const last = new Date(Date.UTC(year, month, 0)).getUTCDate()
  return { from: `${year}-${pad(month)}-01`, to: `${year}-${pad(month)}-${pad(last)}` }
}

/**
 * The period's days { from, to } (either may be '' for an open custom
 * range) and a label for file names: "2026-12", "2026" or
 * "2026-11-01_2026-12-02".
 */
export function periodDays(p) {
  if (p.custom) {
    return { from: p.from, to: p.to, label: [p.from || 'pocetak', p.to || 'danas'].join('_') }
  }
  const days = monthDays(p.year, p.month)
  return { ...days, label: p.month === ALL_MONTHS ? String(p.year) : `${p.year}-${pad(p.month)}` }
}

/** The period's days as the list filter's from/to (unix seconds). */
export function periodQuery(p) {
  const { from, to } = periodDays(p)
  return { from: dayRangeFrom(from), to: dayRangeTo(to) }
}

/** The days of the month/year selection, to start a custom range from. */
export function monthPeriodDays(p) {
  return monthDays(p.year, p.month)
}
