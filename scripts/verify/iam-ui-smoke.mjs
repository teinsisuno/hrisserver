// Smoke test UI User Manager lewat Chrome DevTools Protocol.
//
// Yang diperiksa: menu baru muncul, daftar pengguna tampil, form tambah
// pengguna terbuka, layar matriks izin menampilkan katalog, dan simpan
// matriks benar-benar tersimpan di server (diuji pada role sementara yang
// dibuat lalu dihapus oleh skrip ini sendiri).
//
// Prasyarat:
//   1. API berjalan di APP_PORT (default :8070) dan web/dist sudah dibangun
//   2. Browser dengan --remote-debugging-port=9222
//
// Contoh:
//   chrome --headless=new --remote-debugging-port=9222 --user-data-dir=tmp/chrome about:blank
//   node scripts/verify/iam-ui-smoke.mjs
import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

// Port dibaca dari api/.env supaya skrip tetap benar saat APP_PORT diubah.
function envValue(key, fallback) {
  try {
    const text = readFileSync('api/.env', 'utf8')
    for (const line of text.split(/\r?\n/)) {
      if (line.trim().startsWith('#')) continue
      const index = line.indexOf('=')
      if (index > 0 && line.slice(0, index).trim() === key) return line.slice(index + 1).trim()
    }
  } catch {
    /* .env tidak ada: pakai nilai bawaan */
  }
  return fallback
}

const BASE = process.env.BASE || `http://127.0.0.1:${envValue('APP_PORT', '8070')}`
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

// 1. Login nyata (cookie & preferensi menu dibersihkan lebih dulu, supaya
//    keadaan sidebar yang diperiksa benar-benar keadaan awal).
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

report.sidebar = await evaluate(
  `[...document.querySelectorAll('.ui-nav__item-text')].map((el) => el.innerText.trim()).filter(Boolean)`,
)
report.navCollapsedByDefault = await evaluate(`(() => {
  const parent = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')
  const children = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')
  return {
    parent: parent?.innerText.trim() || '',
    expanded: parent?.getAttribute('aria-expanded') || '',
    childrenVisible: children ? getComputedStyle(children).display !== 'none' : null,
  }
})()`)
if (!report.sidebar.includes('Dashboard') || !report.sidebar.includes('Pengaturan')) {
  problems.push('menu Dashboard / Pengaturan tidak muncul')
}
if (report.navCollapsedByDefault.expanded !== 'false' || report.navCollapsedByDefault.childrenVisible) {
  problems.push('menu induk seharusnya tertutup di halaman dashboard')
}

// 2. Halaman pengguna.
await goto('/admin/platform/pengguna')
await waitFor(`document.querySelectorAll('.ui-table tbody tr').length > 0`, 'daftar pengguna')

// Menu induk harus terbuka otomatis karena halaman aktif ada di dalamnya.
report.navOnPage = await evaluate(`(() => {
  const parent = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')
  const children = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')
  return {
    expanded: parent?.getAttribute('aria-expanded') || '',
    childrenVisible: children ? getComputedStyle(children).display !== 'none' : null,
    items: [...document.querySelectorAll('.ui-nav__item-text')].map((el) => el.innerText.trim()).filter(Boolean),
  }
})()`)
if (report.navOnPage.expanded !== 'true' || !report.navOnPage.childrenVisible) {
  problems.push('menu induk tidak terbuka otomatis di halaman pengguna')
}
if (!report.navOnPage.items.includes('Pengguna') || !report.navOnPage.items.includes('Role & Izin')) {
  problems.push('anak menu Pengguna / Role & Izin tidak tampil')
}

// Buka/tutup manual oleh pengguna.
await evaluate(`document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.click()`)
await sleep(350)
const collapsedByClick = await evaluate(
  `getComputedStyle(document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')).display === 'none'`,
)
await evaluate(`document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.click()`)
await sleep(350)
const expandedByClick = await evaluate(
  `getComputedStyle(document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')).display !== 'none'`,
)
report.navToggle = { collapsedByClick, expandedByClick }
if (!collapsedByClick || !expandedByClick) problems.push('menu induk tidak bisa dibuka/tutup')

// Sidebar diciutkan: anak disembunyikan; klik induk membuka sidebar sekaligus
// menampilkan anaknya.
await evaluate(`document.querySelector('.ui-topbar button')?.click()`)
await sleep(400)
report.navCollapsedSidebar = await evaluate(`(() => {
  const children = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')
  return {
    shellCollapsed: document.querySelector('.ui-shell')?.classList.contains('is-collapsed') || false,
    childrenVisible: children ? getComputedStyle(children).display !== 'none' : null,
  }
})()`)
if (!report.navCollapsedSidebar.shellCollapsed) problems.push('sidebar tidak bisa diciutkan')
if (report.navCollapsedSidebar.childrenVisible) problems.push('anak menu masih tampil saat sidebar ciut')
await shot('iam-sidebar-collapsed.png')

await evaluate(`document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.click()`)
await sleep(450)
report.navExpandFromCollapsed = await evaluate(`(() => {
  const children = document.querySelector('.ui-nav__item--parent[title="Pengaturan"]')?.parentElement?.querySelector('.ui-nav__children')
  return {
    shellCollapsed: document.querySelector('.ui-shell')?.classList.contains('is-collapsed') || false,
    childrenVisible: children ? getComputedStyle(children).display !== 'none' : null,
  }
})()`)
if (report.navExpandFromCollapsed.shellCollapsed || !report.navExpandFromCollapsed.childrenVisible) {
  problems.push('klik induk saat sidebar ciut tidak membuka sidebar + anaknya')
}

report.pengguna = await evaluate(`(() => ({
  title: document.querySelector('.ui-page-title')?.innerText.trim() || '',
  rows: document.querySelectorAll('.ui-table tbody tr').length,
  total: document.querySelector('.ui-table-toolbar .ui-text-xs')?.innerText || '',
  roles: [...document.querySelectorAll('.ui-table tbody tr .ui-badge')].map((el) => el.innerText).slice(0, 8),
  paging: document.querySelector('.ui-pagination')?.innerText.replace(/\\s+/g, ' ').trim() || '',
}))()`)
await setTheme('light')
await shot('iam-pengguna.png')
await setTheme('dark')
await shot('iam-pengguna-dark.png')

// 3. Form tambah pengguna.
await evaluate(`(() => {
  const button = [...document.querySelectorAll('button')].find((el) => el.innerText.includes('Tambah pengguna'))
  button?.click()
  return Boolean(button)
})()`)
await waitFor(`Boolean(document.querySelector('.ui-modal.is-open'))`, 'modal tambah pengguna')
report.form = await evaluate(`(() => {
  const modal = document.querySelector('.ui-modal.is-open')
  return {
    title: modal?.querySelector('.ui-modal__title')?.innerText.trim() || '',
    fields: [...modal.querySelectorAll('.ui-label')].map((el) => el.innerText.trim()),
    switches: modal.querySelectorAll('.ui-switch').length,
  }
})()`)
await sleep(450) // tunggu transisi modal selesai sebelum menangkap layar
await shot('iam-pengguna-form.png')
await evaluate(`(() => {
  const button = [...document.querySelectorAll('.ui-modal.is-open button')].find((el) => el.innerText.trim() === 'Batal')
  button?.click()
  return true
})()`)
await sleep(400)
report.formClosed = await evaluate(`!document.querySelector('.ui-modal.is-open')`)
if (!report.formClosed) problems.push('modal form tidak tertutup')

// 4. Halaman role & izin.
await goto('/admin/platform/role')
await waitFor(`document.querySelectorAll('.iam-role').length > 0`, 'daftar role')
await waitFor(`document.querySelectorAll('.iam-matrix tbody tr').length > 50`, 'matriks izin')
report.role = await evaluate(`(() => ({
  roles: document.querySelectorAll('.iam-role').length,
  matrixRows: document.querySelectorAll('.iam-matrix tbody tr').length,
  groups: document.querySelectorAll('.iam-matrix__group').length,
  checkboxes: document.querySelectorAll('.iam-matrix input[type=checkbox]').length,
  selected: [...document.querySelectorAll('.ui-card-head__title')].pop()?.innerText.trim() || '',
  // Judul kartu flush harus punya napas dari garis kartu (regresi tanpa padding).
  cardHeadPadding: (() => {
    const head = document.querySelector('.iam-split .ui-card-flush > .ui-card-head')
    if (!head) return null
    const style = getComputedStyle(head)
    return { top: parseInt(style.paddingTop, 10), left: parseInt(style.paddingLeft, 10) }
  })(),
}))()`)
if (
  !report.role.cardHeadPadding ||
  report.role.cardHeadPadding.top < 12 ||
  report.role.cardHeadPadding.left < 12
) {
  problems.push('kepala kartu flush tidak ber-padding')
}
await setTheme('light')
await shot('iam-role.png')
await setTheme('dark')
await shot('iam-role-dark.png')

// 5. Simpan matriks pada role sementara (dibuat lalu dihapus skrip ini).
const roleCode = `uji${Date.now().toString().slice(-9)}`
const created = await evaluate(`(async () => {
  const response = await fetch('/api/v1/core/roles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ code: ${JSON.stringify(roleCode)}, name: 'Uji UI', engine_access: ['core'] }),
  })
  return { status: response.status, body: await response.json() }
})()`)
if (created.status !== 201) problems.push(`gagal membuat role uji (${created.status})`)
const roleId = created.body?.data?.id

if (roleId) {
  await goto('/admin/platform/role')
  await waitFor(`document.querySelectorAll('.iam-role').length > 0`, 'daftar role (ulang)')
  await evaluate(`(() => {
    const card = [...document.querySelectorAll('.iam-role')].find((el) => el.innerText.includes(${JSON.stringify(roleCode)}))
    card?.click()
    return Boolean(card)
  })()`)
  await waitFor(
    `[...document.querySelectorAll('.ui-card-head__title')].some((el) => el.innerText.includes('Uji UI'))`,
    'role uji terpilih',
  )
  await sleep(600)

  const toggled = await evaluate(`(() => {
    const rows = [...document.querySelectorAll('.iam-matrix tbody tr')]
    const find = (code) => rows.find((row) => row.querySelector('.ui-mono')?.innerText.trim() === code)
    const employee = find('employee')
    const impor = find('employee.import')
    if (!employee || !impor) return 0
    const boxes = employee.querySelectorAll('input[type=checkbox]')
    boxes[0]?.click() // Lihat
    boxes[1]?.click() // Tambah
    impor.querySelector('input[type=checkbox]')?.click() // aksi impor (C)
    return document.querySelectorAll('.iam-matrix input[type=checkbox]:checked').length
  })()`)
  report.matrixChecked = toggled
  if (toggled !== 3) problems.push(`centang matriks tidak sesuai (${toggled})`)

  await evaluate(`(() => {
    const button = [...document.querySelectorAll('button')].find((el) => el.innerText.includes('Simpan matriks'))
    button?.click()
    return true
  })()`)
  await sleep(1200)

  const saved = await evaluate(`(async () => {
    const response = await fetch('/api/v1/core/roles/${roleId}/permissions')
    const body = await response.json()
    return body.data.items
  })()`)
  report.saved = saved
  const employee = saved.find((item) => item.resource === 'employee')
  const impor = saved.find((item) => item.resource === 'employee.import')
  if (!employee?.v || !employee?.c) problems.push('izin employee tidak tersimpan')
  if (!impor?.v || !impor?.c || impor?.u) problems.push('izin aksi impor tidak mengikuti aturan V+C')

  const removed = await evaluate(`(async () => {
    const response = await fetch('/api/v1/core/roles/${roleId}', { method: 'DELETE' })
    return response.status
  })()`)
  if (removed !== 200) problems.push(`gagal menghapus role uji (${removed})`)
  await goto('/admin/platform/role')
}

// 6. Konsol dan request gagal.
const failedRequests = [
  ...new Set(
    events
      .filter(
        (event) =>
          event.method === 'Network.responseReceived' && event.params.response.status >= 400,
      )
      .map((event) => `${event.params.response.status} ${event.params.response.url}`),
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
  report.pengguna.rows > 0 &&
  report.pengguna.title === 'Pengguna' &&
  report.form.title === 'Tambah pengguna' &&
  report.role.roles >= 7 &&
  report.role.matrixRows > 100

ws.close()
if (!ok) {
  console.error('\nSMOKE UI IAM GAGAL\n' + problems.map((item) => ` - ${item}`).join('\n'))
  process.exit(1)
}
console.log('\nSMOKE UI IAM LOLOS')

