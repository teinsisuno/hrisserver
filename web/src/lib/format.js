// Pemformatan tampilan. Angka & tanggal selalu diformat di frontend agar
// backend hanya mengirim nilai mentah.

const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const number = new Intl.NumberFormat('id-ID')

export function formatRupiah(value) {
  return rupiah.format(Number(value || 0))
}

// Ringkas untuk kartu: 1.250.000 → "Rp 1,3 jt"; 1.250.000.000 → "Rp 1,3 M".
export function formatRupiahShort(value) {
  const amount = Number(value || 0)
  if (amount === 0) return 'Rp 0'
  if (amount >= 1_000_000_000) return `Rp ${trim(amount / 1_000_000_000)} M`
  if (amount >= 1_000_000) return `Rp ${trim(amount / 1_000_000)} jt`
  if (amount >= 1_000) return `Rp ${trim(amount / 1_000)} rb`
  return formatRupiah(amount)
}

export function formatNumber(value) {
  return number.format(Number(value || 0))
}

export function formatDateLong(value) {
  if (!value) return '—'
  const date = parseDate(value)
  if (!date) return String(value)
  return new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(date)
}

export function formatDateShort(value) {
  if (!value) return '—'
  const date = parseDate(value)
  if (!date) return String(value)
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  }).format(date)
}

export function formatTime(value) {
  if (!value) return '—'
  const date = parseDate(value)
  if (!date) return String(value)
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export function initials(name) {
  if (!name) return '?'
  const parts = String(name).trim().split(/\s+/).slice(0, 2)
  return parts.map((part) => part.charAt(0).toUpperCase()).join('') || '?'
}

export function greeting(date = new Date()) {
  const hour = date.getHours()
  if (hour < 11) return 'Selamat pagi'
  if (hour < 15) return 'Selamat siang'
  if (hour < 19) return 'Selamat sore'
  return 'Selamat malam'
}

function parseDate(value) {
  if (value instanceof Date) return value
  const text = String(value)
  const date = new Date(text)
  return Number.isNaN(date.getTime()) ? null : date
}

function trim(value) {
  const rounded = Math.round(value * 10) / 10
  return String(rounded).replace('.', ',')
}
