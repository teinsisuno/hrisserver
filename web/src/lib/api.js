// Klien HTTP tunggal untuk kedua engine.
//
// Cookie sesi HttpOnly dikirim otomatis (same-origin), jadi tidak ada token
// yang disimpan di JavaScript. Engine ditentukan oleh path, mis.
// api.get('/core/dashboard').

const BASE = '/api/v1'

export class ApiError extends Error {
  constructor(message, { status, code, fields } = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields || {}
  }
}

async function request(path, { method = 'GET', body, signal, withMeta = false } = {}) {
  const headers = { Accept: 'application/json' }
  // FormData mengirim multipart: Content-Type (beserta boundary) diisi browser,
  // jadi header tidak boleh ditulis tangan.
  const multipart = typeof FormData !== 'undefined' && body instanceof FormData
  if (body !== undefined && !multipart) {
    headers['Content-Type'] = 'application/json'
  }

  let response
  try {
    response = await fetch(BASE + path, {
      method,
      headers,
      credentials: 'same-origin',
      body: body === undefined ? undefined : multipart ? body : JSON.stringify(body),
      signal,
    })
  } catch (error) {
    if (error.name === 'AbortError') throw error
    throw new ApiError('Tidak dapat menghubungi server.', { status: 0, code: 'network_error' })
  }

  if (response.status === 204) return null

  const text = await response.text()
  let payload = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = null
    }
  }

  if (!response.ok) {
    const detail = payload?.error || {}
    // Sesi habis: bersihkan dan kembali ke login (sekali saja).
    if (response.status === 401 && !path.startsWith('/auth/login') && !location.pathname.startsWith('/login')) {
      location.assign('/login?expired=1')
    }
    throw new ApiError(detail.message || 'Permintaan gagal.', {
      status: response.status,
      code: detail.code,
      fields: detail.fields,
    })
  }

  if (withMeta) {
    return { data: payload?.data ?? null, meta: payload?.meta ?? null }
  }
  return payload?.data ?? null
}

export const api = {
  get: (path, options) => request(path, { ...options, method: 'GET' }),
  // page: seperti get, tetapi mempertahankan meta paginasi { page, per_page, total, last_page }.
  page: (path, options) => request(path, { ...options, method: 'GET', withMeta: true }),
  post: (path, body, options) => request(path, { ...options, method: 'POST', body }),
  // upload: multipart (FormData) — dipakai unggah logo, lampiran, impor.
  upload: (path, formData, options) => request(path, { ...options, method: 'POST', body: formData }),
  put: (path, body, options) => request(path, { ...options, method: 'PUT', body }),
  patch: (path, body, options) => request(path, { ...options, method: 'PATCH', body }),
  delete: (path, options) => request(path, { ...options, method: 'DELETE' }),
}
