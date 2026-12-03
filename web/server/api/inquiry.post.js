// POST /api/inquiry { email, phone?, name?, items: [{ sku, quantity (1–5000, default 1) }], message?, website? }
// — emails the order inquiry form to the shop (InquiryService.Send).
// Validated with the form's own schema (shared/utils/inquirySchema.js); the
// backend validates again and rate-limits per client IP. "website" is a
// honeypot: bots fill it, people never see it.
export default defineEventHandler(async (event) => {
  const body = await jsonBody(event)
  if (typeof body.website === 'string' && body.website.trim()) return { ok: true }

  const parsed = inquirySchema().safeParse(body)
  if (!parsed.success) {
    const message = parsed.error.issues.map((i) => `${i.path.join('.') || 'body'}: ${i.message}`).join('; ')
    throw createError({ statusCode: 400, data: { error: { code: 'INVALID_ARGUMENT', message } } })
  }

  try {
    await grpcCall(inquiryClient(), 'Send', parsed.data, { clientIp: clientIp(event) || 'unknown' })
  } catch (err) {
    throw mapGrpcError(err)
  }
  return { ok: true }
})
