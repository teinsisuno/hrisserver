// Smoke test UI modul Setting (profil cabang + identitas instalasi) lewat
// Chrome DevTools Protocol.
//
// Yang diperiksa: menu baru muncul, halaman profil cabang menampilkan data
// cabang, validasi 422 tampil per field, simpan benar-benar tersimpan di
// server, unggah logo tampil sebagai gambar, dan halaman identitas instalasi
// memuat ringkasan database/folder. Setelah selesai, data cabang dikembalikan
// ke keadaan semula.
//
// Prasyarat:
//   1. API berjalan (APP_PORT di api/.env; default 8091) dan web/dist terbaru
//   2. Browser dengan --remote-debugging-port=9222
//
// Contoh:
//   msedge --headless=new --remote-debugging-port=9222 --user-data-dir=tmp/edge-profile about:blank
//   node scripts/verify/setting-ui-smoke.mjs
import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

function envValue(key, fallback) {
  try {
    const text = readFileSync('api/.env', 'utf8')
    for (const line of text.split(/\r?\n/)) {
      if (line.trim().startsWith('#')) continue
      const index = line.indexOf('=')
      if (index > 0 && line.slice(0, index).trim() === key) {
        return line.slice(index + 1).trim()
      }
    }
  } catch {
    /* .env tidak ada: pakai nilai bawaan */
  }
  return fallback
}

const BASE = process.env.BASE || `http://127.0.0.1:${envValue('APP_PORT', '8091')}`
const EMAIL = process.env.SMOKE_EMAIL || 'superadmin@uranop.com'
const PASSWORD = process.env.SMOKE_PASSWORD || 'PassTersulit2026'
const OUT = process.env.OUT || 'docs/screenshots'

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

async function waitForJson(url, attempts = 40) {
  for (let i = 0; i < attempts; i++) {
    try {
      const response = await fetch(url)
      if (response.ok) return response.json()
    } catch {
      /* browser belum siap */
    }
    await sleep(250)
  }
  throw new Error(`tidak bisa menghubungi ${url}`)
}

const version = await waitForJson('http://127.0.0.1:9222/json/version')
const ws = new WebSocket(version.webSocketDebuggerUrl)
await new Promise((resolve, reject) => {
  ws.addEventListener('open', resolve, { once: true })
  ws.addEventListener('error', reject, { once: true })
})

let nextId = 1
const pending = new Map()
const events = []

ws.addEventListener('message', (event) => {
  const message = JSON.parse(event.data)
  if (message.id && pending.has(message.id)) {
    const { resolve, reject } = pending.get(message.id)
    pending.delete(message.id)
    if (message.error) reject(new Error(JSON.stringify(message.error)))
    else resolve(message.result)
    return
  }
  events.push(message)
})

function send(method, params = {}, sessionId) {
  const id = nextId++
  const payload = { id, method, params }
  if (sessionId) payload.sessionId = sessionId
  ws.send(JSON.stringify(payload))
  return new Promise((resolve, reject) => pending.set(id, { resolve, reject }))
}

const { targetId } = await send('Target.createTarget', { url: 'about:blank' })
const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true })
const call = (method, params) => send(method, params, sessionId)

await call('Page.enable')
await call('Runtime.enable')
await call('Network.enable')
await call('Emulation.setDeviceMetricsOverride', {
  width: 1440,
  height: 1200,
  deviceScaleFactor: 1,
  mobile: false,
})

async function evaluate(expression) {
  const result = await call('Runtime.evaluate', {
    expression,
    awaitPromise: true,
    returnByValue: true,
  })
  if (result.exceptionDetails) {
    throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text)
  }
  return result.result.value
}

async function waitFor(expression, label, attempts = 40) {
  for (let i = 0; i < attempts; i++) {
    if (await evaluate(expression)) return true
    await sleep(250)
  }
  throw new Error(`tidak selesai menunggu: ${label}`)
}

async function goto(path) {
  await call('Page.navigate', { url: `${BASE}${path}?t=${Date.now()}` })
  await sleep(900)
}

async function shot(name) {
  const { data } = await call('Page.captureScreenshot', { format: 'png' })
  writeFileSync(join(OUT, name), Buffer.from(data, 'base64'))
}

async function setTheme(mode) {
  await evaluate(
    mode === 'dark'
      ? `document.documentElement.classList.add('dark'); localStorage.setItem('theme','dark')`
      : `document.documentElement.classList.remove('dark'); localStorage.setItem('theme','light')`,
  )
  await sleep(250)
}

const report = {}
const problems = []

// 1. Login nyata. Cookie & preferensi menu dibersihkan lebih dulu supaya yang
//    diperiksa adalah keadaan awal, bukan sisa sesi sebelumnya.
await call('Network.clearBrowserCookies')
await goto('/login')
await sleep(800)
await evaluate(`(() => {
  localStorage.removeItem('hris:nav:open')
  const setValue = (selector, value) => {
    const input = document.querySelector(selector)
    if (!input) return false
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set
    setter.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
    return true
  }
  setValue('#login-email', ${JSON.stringify(EMAIL)})
  setValue('#login-password', ${JSON.stringify(PASSWORD)})
  document.querySelector('form')?.requestSubmit()
  return true
})()`)
await waitFor(`location.pathname === '/admin/dashboard'`, 'login selesai')

// 2. Data asli cabang, untuk dikembalikan di akhir.
const original = await evaluate(`(async () => {
  const response = await fetch('/api/v1/core/setting/branch')
  const body = await response.json()
  return body.data
})()`)
report.original = {
  name: original.name,
  company_name: original.company_name,
  pic_name: original.pic_name,
  logo_url: original.logo_url,
  pic_signature_url: original.pic_signature_url,
  updated_at: original.updated_at,
}

// 3. Halaman profil cabang.
await goto('/admin/setting/profil-cabang')
await waitFor(`document.querySelector('.ui-page-title')?.innerText.trim() === 'Profil Cabang'`, 'judul profil cabang')
await waitFor(`document.querySelectorAll('.set-kv > div').length > 0`, 'ringkasan ikatan instalasi')

report.profil = await evaluate(`(() => ({
  title: document.querySelector('.ui-page-title')?.innerText.trim() || '',
  labels: [...document.querySelectorAll('.ui-form-grid .ui-label')].map((el) => el.innerText.trim()),
  code: document.querySelector('.ui-form-grid input[disabled]')?.value || '',
  companyName: document.querySelector('.ui-form-grid input[name="company_name"]')?.value || '',
  name: document.querySelector('.ui-form-grid input[name="name"]')?.value || '',
  picName: document.querySelector('.ui-form-grid input[name="pic_name"]')?.value || '',
  hrManagerName: document.querySelector('.ui-form-grid input[name="hr_manager_name"]')?.value || '',
  timezone: document.querySelector('.set-select')?.value || '',
  disabledFields: document.querySelectorAll('.ui-form-grid .ui-control[disabled]').length,
  kv: [...document.querySelectorAll('.set-kv dt')].map((el) => el.innerText.trim()),
  nav: [...document.querySelectorAll('.ui-nav__item-text')].map((el) => el.innerText.trim()).filter(Boolean),
  saveDisabled: [...document.querySelectorAll('button')].find((el) => el.innerText.includes('Simpan profil'))?.disabled ?? null,
  signatureCard: Boolean(document.querySelector('.set-sign')),
}))()`)

if (report.profil.title !== 'Profil Cabang') problems.push('judul halaman profil cabang salah')
if (!report.profil.nav.includes('Profil Cabang')) problems.push('menu Profil Cabang tidak muncul')
if (!report.profil.nav.includes('Identitas Instalasi')) problems.push('menu Identitas Instalasi tidak muncul')
if (report.profil.code !== original.code) problems.push('kode cabang tidak ditampilkan')
if (report.profil.name !== original.name) problems.push('nama cabang tidak termuat di form')
if (report.profil.companyName !== original.company_name) problems.push('nama perusahaan tidak termuat di form')
for (const label of ['Nama perusahaan', 'Nama cabang', 'Nama PIC / Branch Manager', 'Nama HR Manager', 'NPWP']) {
  if (!report.profil.labels.includes(label)) problems.push(`field "${label}" tidak ada`)
}
if (!report.profil.signatureCard) problems.push('kartu tanda tangan tidak tampil')
if (!report.profil.saveDisabled) problems.push('tombol simpan seharusnya mati sebelum ada perubahan')

await setTheme('light')
await shot('setting-profil-cabang.png')
await setTheme('dark')
await shot('setting-profil-cabang-dark.png')
await setTheme('light')

// 4. Validasi server tampil per field (nama perusahaan kosong + NPWP salah).
//    Nilai diisi dan tombol diklik pada dua langkah terpisah: Vue memperbarui
//    state `dirty` secara asinkron, jadi klik pada langkah yang sama masih
//    mengenai tombol yang disabled.
await evaluate(`(() => {
  const setValue = (selector, value) => {
    const input = document.querySelector(selector)
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set
    setter.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  }
  setValue('.ui-form-grid input[name="company_name"]', '   ')
  setValue('.ui-form-grid input[name="npwp"]', '123')
  return true
})()`)
await sleep(350)
await evaluate(`(() => {
  const button = [...document.querySelectorAll('button')].find((el) => el.innerText.includes('Simpan profil'))
  button?.click()
  return true
})()`)
await waitFor(`document.querySelectorAll('.ui-form-grid .ui-error').length >= 2`, 'error validasi tampil')
report.validation = await evaluate(
  `[...document.querySelectorAll('.ui-form-grid .ui-error')].map((el) => el.innerText.trim())`,
)
if (!report.validation.some((text) => text.includes('perusahaan'))) {
  problems.push('error nama perusahaan wajib tidak tampil')
}
if (!report.validation.some((text) => text.includes('NPWP'))) problems.push('error NPWP tidak tampil')

// Ubah nama cabang & PIC sungguhan lalu simpan (nilai asli dikembalikan setelah diuji).
const trialName = `${original.name} (uji)`
const trialPic = `${original.pic_name || 'PIC Uji'} (uji)`
await evaluate(`(() => {
  const setValue = (selector, value) => {
    const input = document.querySelector(selector)
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set
    setter.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  }
  setValue('.ui-form-grid input[name="company_name"]', ${JSON.stringify(original.company_name || '')})
  setValue('.ui-form-grid input[name="npwp"]', ${JSON.stringify(original.npwp || '')})
  setValue('.ui-form-grid input[name="name"]', ${JSON.stringify(trialName)})
  setValue('.ui-form-grid input[name="pic_name"]', ${JSON.stringify(trialPic)})
  return true
})()`)
await sleep(350)
await evaluate(`(() => {
  const button = [...document.querySelectorAll('button')].find((el) => el.innerText.includes('Simpan profil'))
  button?.click()
  return true
})()`)
await waitFor(`Boolean(document.querySelector('.ui-toast.is-success'))`, 'toast simpan profil')
report.saved = await evaluate(`(async () => {
  const response = await fetch('/api/v1/core/setting/branch')
  return (await response.json()).data
})()`)
if (report.saved.name !== trialName) problems.push('nama cabang tidak tersimpan')
if (report.saved.pic_name !== trialPic) problems.push('nama PIC tidak tersimpan')
if (report.saved.company_name !== original.company_name) problems.push('nama perusahaan berubah tanpa diminta')
if (original.npwp && report.saved.npwp !== original.npwp) problems.push('NPWP berubah saat disimpan ulang')
if (!report.saved.updated_by?.name) problems.push('jejak updated_by tidak terisi')

// 5. Logo: hanya diuji bila cabang belum punya logo, supaya logo pemilik
//    aplikasi tidak terhapus oleh skrip verifikasi.
report.logo = { skipped: Boolean(original.logo_url) }
if (!original.logo_url) {
  const uploaded = await evaluate(`(async () => {
    const canvas = document.createElement('canvas')
    canvas.width = 360
    canvas.height = 120
    const ctx = canvas.getContext('2d')
    ctx.fillStyle = '#0f766e'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.fillStyle = '#ffffff'
    ctx.font = 'bold 40px sans-serif'
    ctx.fillText('KSM', 24, 76)
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png'))
    const body = new FormData()
    body.append('file', new File([blob], 'logo-uji.png', { type: 'image/png' }))
    const response = await fetch('/api/v1/core/setting/branch/logo', { method: 'POST', body })
    return { status: response.status, data: (await response.json()).data }
  })()`)
  report.logo.upload = uploaded.status
  if (uploaded.status !== 200 || !uploaded.data?.logo_url) problems.push(`unggah logo gagal (${uploaded.status})`)

  await goto('/admin/setting/profil-cabang')
  await waitFor(`Boolean(document.querySelector('.set-logo__img'))`, 'pratinjau logo')
  await sleep(400)
  report.logo.preview = await evaluate(`(() => {
    const img = document.querySelector('.set-logo__img')
    return { src: img.getAttribute('src'), width: img.naturalWidth, height: img.naturalHeight }
  })()`)
  if (!report.logo.preview.width) problems.push('gambar logo tidak termuat di halaman')
  await setTheme('light')
  await shot('setting-profil-cabang-logo.png')

  const removed = await evaluate(`(async () => {
    const response = await fetch('/api/v1/core/setting/branch/logo', { method: 'DELETE' })
    return { status: response.status, data: (await response.json()).data }
  })()`)
  report.logo.delete = removed.status
  if (removed.status !== 200 || removed.data?.logo_url) problems.push('hapus logo gagal')
}

// 5b. Tanda tangan PIC: gambar di kanvas modal, simpan, lalu hapus.
//     Dilewati bila cabang sudah punya tanda tangan (milik pemilik aplikasi).
report.signature = { skipped: Boolean(original.pic_signature_url) }
if (!original.pic_signature_url) {
  await evaluate(`(() => {
    const button = [...document.querySelectorAll('button')].find((el) =>
      el.innerText.includes('Gambar tanda tangan'),
    )
    button?.click()
    return Boolean(button)
  })()`)
  await waitFor(
    `Boolean(document.querySelector('.ui-modal.is-open .set-sign__canvas'))`,
    'modal tanda tangan terbuka',
  )
  await sleep(500) // kanvas diukur setelah transisi modal

  const drawn = await evaluate(`(() => {
    const canvas = document.querySelector('.ui-modal.is-open .set-sign__canvas')
    if (!canvas) return false
    const rect = canvas.getBoundingClientRect()
    const fire = (type, x, y, buttons) =>
      canvas.dispatchEvent(
        new PointerEvent(type, {
          bubbles: true,
          cancelable: true,
          composed: true,
          pointerId: 1,
          pointerType: 'mouse',
          isPrimary: true,
          buttons,
          clientX: rect.left + x,
          clientY: rect.top + y,
        }),
      )
    fire('pointerdown', 40, 140, 1)
    for (let i = 1; i <= 60; i++) {
      fire('pointermove', 40 + i * 4.5, 140 - Math.sin(i / 7) * 55, 1)
    }
    fire('pointerup', 310, 140, 0)
    return true
  })()`)
  // Tombol baru aktif setelah Vue memproses hasInk, jadi diperiksa terpisah.
  await sleep(300)
  const ready = await evaluate(`(() => {
    const button = [...document.querySelectorAll('.ui-modal.is-open button')].find((el) =>
      el.innerText.includes('Simpan tanda tangan'),
    )
    return { ink: true, saveEnabled: Boolean(button) && !button.disabled }
  })()`)
  report.signature.drawn = ready
  if (!drawn || !ready?.saveEnabled) {
    problems.push('tombol simpan tanda tangan tetap mati setelah digambar')
  }

  await evaluate(`(() => {
    const button = [...document.querySelectorAll('.ui-modal.is-open button')].find((el) =>
      el.innerText.includes('Simpan tanda tangan'),
    )
    button?.click()
    return true
  })()`)
  await waitFor(
    `document.querySelector('.set-sign__img')?.naturalWidth > 0 && !document.querySelector('.ui-modal.is-open')`,
    'tanda tangan tersimpan dan tampil',
  )
  // Nama cabang dikembalikan lebih dulu, lalu halaman dimuat ulang: muat ulang
  // juga membersihkan toast sehingga tangkapan layar bersih.
  await evaluate(`(async () => {
    await fetch('/api/v1/core/setting/branch', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: ${JSON.stringify(original.name)} }),
    })
    return true
  })()`)
  await goto('/admin/setting/profil-cabang')
  await waitFor(
    `document.querySelector('.set-sign__img')?.naturalWidth > 0 &&
     document.querySelector('.ui-form-grid input[name="name"]')?.value === ${JSON.stringify(original.name)}`,
    'tanda tangan tampil setelah halaman dimuat ulang',
  )
  await sleep(400)

  report.signature.saved = await evaluate(`(async () => {
    const response = await fetch('/api/v1/core/setting/branch')
    const branch = (await response.json()).data
    const image = document.querySelector('.set-sign__img')
    return {
      url: branch.pic_signature_url,
      previewWidth: image?.naturalWidth ?? 0,
      caption: document.querySelector('.set-sign__caption')?.innerText.trim() || '',
    }
  })()`)
  if (!report.signature.saved.url) problems.push('tanda tangan tidak tersimpan di server')
  if (!report.signature.saved.previewWidth) problems.push('pratinjau tanda tangan tidak termuat')
  if (!report.signature.saved.caption.includes('Penanda tangan')) {
    problems.push('nama PIC tidak tercetak di bawah pratinjau tanda tangan')
  }

  await setTheme('light')
  await shot('setting-profil-cabang-ttd.png')

  const removedSig = await evaluate(`(async () => {
    const response = await fetch('/api/v1/core/setting/branch/signature', { method: 'DELETE' })
    return { status: response.status, data: (await response.json()).data }
  })()`)
  report.signature.delete = removedSig.status
  if (removedSig.status !== 200 || removedSig.data?.pic_signature_url) {
    problems.push('hapus tanda tangan gagal')
  }
}

// 5c. Kembalikan data asli (nama cabang & PIC) lalu muat ulang halaman.
const restored = await evaluate(`(async () => {
  const response = await fetch('/api/v1/core/setting/branch', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      name: ${JSON.stringify(original.name)},
      pic_name: ${JSON.stringify(original.pic_name || '')},
      npwp: ${JSON.stringify(original.npwp || '')},
    }),
  })
  return response.status
})()`)
report.restored = restored
if (restored !== 200) problems.push(`gagal mengembalikan data cabang (${restored})`)

await goto('/admin/setting/profil-cabang')
await waitFor(
  `document.querySelector('.ui-form-grid input[name="name"]')?.value === ${JSON.stringify(original.name)}`,
  'nama cabang kembali seperti semula',
)

// 6. Halaman identitas instalasi.
await goto('/admin/setting/instalasi')
await waitFor(
  `document.querySelector('.ui-page-title')?.innerText.trim() === 'Identitas Instalasi'`,
  'judul identitas instalasi',
)
await waitFor(`document.querySelectorAll('.set-kv > div').length >= 15`, 'ringkasan instalasi')
report.instalasi = await evaluate(`(() => {
  const text = (selector) => document.querySelector(selector)?.innerText.trim() || ''
  const rows = [...document.querySelectorAll('.set-kv dt')].map((el) => el.innerText.trim())
  return {
    title: text('.ui-page-title'),
    rows,
    migrations: document.querySelectorAll('.set-migrations li').length,
    badges: [...document.querySelectorAll('.set-kv .ui-badge')].map((el) => el.innerText.trim()),
    storagePath: [...document.querySelectorAll('.set-kv > div')]
      .find((row) => row.querySelector('dt')?.innerText.trim() === 'Storage')?.querySelector('dd')?.innerText.trim() || '',
  }
})()`)
if (!report.instalasi.rows.includes('Kunci instalasi')) problems.push('kunci instalasi tidak tampil')
if (!report.instalasi.rows.includes('Nama perusahaan')) problems.push('nama perusahaan tidak tampil di instalasi')
if (!report.instalasi.rows.includes('Nama cabang')) problems.push('nama cabang tidak tampil di instalasi')
if (!report.instalasi.rows.includes('Nama database')) problems.push('nama database tidak tampil')
if (report.instalasi.migrations < 5) problems.push('riwayat migrasi tidak tampil')
if (!report.instalasi.badges.includes('Cocok')) problems.push('status kecocokan cabang tidak tampil')

await setTheme('light')
await shot('setting-instalasi.png')
await setTheme('dark')
await shot('setting-instalasi-dark.png')
await setTheme('light')

// 7. Konsol dan request gagal. 422 pada PUT profil cabang adalah bagian uji
//    validasi di langkah 4, jadi tidak dihitung sebagai kegagalan.
const failedRequests = [
  ...new Set(
    events
      .filter(
        (event) =>
          event.method === 'Network.responseReceived' && event.params.response.status >= 400,
      )
      .map((event) => `${event.params.response.status} ${event.params.response.url}`)
      .filter((line) => !(line.startsWith('422 ') && line.includes('/core/setting/branch'))),
  ),
]
const errors = events
  .filter((event) => event.method === 'Runtime.exceptionThrown')
  .map((event) => event.params.exceptionDetails.text || 'exception')
  .concat(
    events
      .filter(
        (event) => event.method === 'Runtime.consoleAPICalled' && event.params.type === 'error',
      )
      .map((event) => event.params.args.map((arg) => arg.value ?? arg.description).join(' ')),
  )

report.failedRequests = failedRequests
report.errors = errors
console.log(JSON.stringify(report, null, 2))

const ok =
  problems.length === 0 &&
  failedRequests.length === 0 &&
  errors.length === 0 &&
  report.profil.labels.length >= 7 &&
  report.instalasi.migrations >= 5

ws.close()
if (!ok) {
  console.error('\nSMOKE UI SETTING GAGAL\n' + problems.map((item) => ` - ${item}`).join('\n'))
  process.exit(1)
}
console.log('\nSMOKE UI SETTING LOLOS')
