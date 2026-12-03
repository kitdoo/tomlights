// POST /api/admin/faq { question, answer, published, sortPosition }
export default defineEventHandler(async (event) => {
  const body = await jsonBody(event)
  const res = await adminCall(event, faqClient(), 'Create', faqFields(body))
  return res.faq
})
