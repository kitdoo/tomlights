// POST /api/admin/uploads (multipart "file") — proxied to the backend HTTP
// upload endpoint with the session token. The body size is capped by
// middleware/bodyLimit.js before it is read; the backend verifies the token
// and re-validates type/size.
const CODE_BY_STATUS = {
  400: 'INVALID_ARGUMENT',
  401: 'UNAUTHENTICATED',
  413: 'FILE_TOO_LARGE',
  415: 'UNSUPPORTED_TYPE',
}

export default defineEventHandler(async (event) => {
  const token = requireAdminToken(event)
  const config = useRuntimeConfig()

  if (!String(getHeader(event, 'content-type') || '').toLowerCase().startsWith('multipart/form-data')) {
    throw createError({ statusCode: 415, data: { error: { code: 'UNSUPPORTED_TYPE', message: 'multipart/form-data expected' } } })
  }
  const parts = await readMultipartFormData(event)
  const files = (parts || []).filter((p) => p.name === 'file')
  if (files.length !== 1) {
    throw createError({ statusCode: 400, data: { error: { code: 'INVALID_ARGUMENT', message: 'exactly one "file" field expected' } } })
  }
  const file = files[0]
  if (file.data.length > (Number(config.uploadMaxBytes) || 5 << 20)) {
    throw createError({ statusCode: 413, data: { error: { code: 'FILE_TOO_LARGE', message: 'Upload failed' } } })
  }
  const form = new FormData()
  form.append('file', new Blob([file.data], { type: file.type || 'application/octet-stream' }), file.filename || 'upload')

  try {
    const res = await $fetch(`${config.backendHttpUrl}/v1/admin/uploads`, {
      method: 'POST',
      headers: { authorization: `Bearer ${token}` },
      body: form,
    })
    return { path: res?.data?.path || res?.path }
  } catch (err) {
    const status = err?.response?.status || 502
    if (status === 401) clearAdminToken(event)
    throw createError({
      statusCode: status,
      data: { error: { code: CODE_BY_STATUS[status] || 'INTERNAL', message: 'Upload failed' } },
    })
  }
})
