import { ApiError } from '@/lib/api'

// Mengunduh berkas dari endpoint yang memakai sesi cookie. Dipakai ekspor CSV
// dan templat impor; bukan komponen UI karena hanya menyentuh browser.
export async function downloadFile(path, fallbackName = 'berkas.csv') {
  let response
  try {
    response = await fetch(`/api/v1${path}`, { credentials: 'same-origin' })
  } catch {
    throw new ApiError('Tidak dapat menghubungi server.', { status: 0, code: 'network_error' })
  }
  if (!response.ok) {
    let message = 'Berkas gagal diunduh.'
    try {
      const payload = await response.json()
      message = payload?.error?.message || message
    } catch {
      // balasan bukan JSON (mis. 403 HTML) — pakai pesan bawaan
    }
    throw new ApiError(message, { status: response.status })
  }

  const disposition = response.headers.get('Content-Disposition') ?? ''
  const match = disposition.match(/filename="?([^";]+)"?/i)
  const name = match?.[1] ?? fallbackName
  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = name
  document.body.appendChild(anchor)
  anchor.click()
  anchor.remove()
  URL.revokeObjectURL(url)
}
