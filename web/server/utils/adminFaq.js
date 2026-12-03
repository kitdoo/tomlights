/** Fields the admin may send on FAQ create/update. */
export function faqFields(fields = {}) {
  const out = {}
  if (typeof fields.question === 'string') out.question = fields.question
  if (typeof fields.answer === 'string') out.answer = fields.answer
  if (fields.sortPosition !== undefined) out.sortPosition = Math.max(0, Math.trunc(Number(fields.sortPosition) || 0))
  return out
}
