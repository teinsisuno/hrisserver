// Smoke UI modul Karyawan — item 2 (Pengelolaan Karyawan).
//
// Membuka halaman Pengelolaan Karyawan, memeriksa tabel manajemen dan modal
// pengakhiran, lalu membuka tab Riwayat Pekerjaan pada profil untuk memastikan
// tombol pergerakan dan modalnya tersedia.
//
// Prasyarat: API berjalan, web/dist terbaru, Edge/Chrome headless di :9222,
// dan work base memiliki minimal satu karyawan (jalankan smoke API lebih dulu).
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

function envValue(key, fallback) {
  try {
    const text = readFileSync('api/.env', 'utf8')
    for (const line of text.split(/\r?\n/)) {
      if (line.trim().startsWith('#')) continue
      const index = line.indexOf('=')
      if (index > 0 && line.slice(0, index).trim() === key) return line.slice(index + 1).trim()
    }
  } catch {
    /* pakai bawaan */
  }
  return fallback
}

const BASE = process.env.BASE || `http://127.0.0.1:${envValue('APP_PORT', '8070')}`
const EMAIL = process.env.SMOKE_EMAIL || 'superadmin@uranop.com'
const PASSWORD = process.env.SMOKE_PASSWORD || 'PassTersulit2026'
const OUT = process.env.OUT || 'docs/screenshots'
mkdirSync(OUT, { recursive: true })

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

async function waitForJson(url, attempts = 40) {
  for (let i = 0; i < attempts; i++) {
    try {
      const response = await fetch(url)
      if (response.ok) return response.json()
    } catch {
      /* chrome belum siap */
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
await call('Log.enable')
await call('Network.enable')
await call('Emulation.setDeviceMetricsOverride', {
  width: 1366,
  height: 1200,
  deviceScaleFactor: 1,
  mobile: false,
})

async function evaluate(expression) {
  const result = await call('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.text || 'evaluate gagal')
  return result.result.value
}

async function shot(name) {
  const { data } = await call('Page.captureScreenshot', { format: 'png' })
  writeFileSync(join(OUT, name), Buffer.from(data, 'base64'))
}

async function navigate(path) {
  events.length = 0
  await call('Page.navigate', { url: `${BASE}${path}${path.includes('?') ? '&' : '?'}x=${Date.now()}` })
  await sleep(1900)
  return evaluate(`(() => ({
    path: location.pathname + location.search,
    heading: document.querySelector('.ui-page-title')?.innerText || '',
    rows: document.querySelectorAll('.ui-table tbody tr').length,
    tabs: document.querySelectorAll('.ui-tab').length,
    text: document.body.innerText.slice(0, 1200),
  }))()`)
}

function pageProblems() {
  const failedRequests = [
    ...new Set(
      events
        .filter((event) => event.method === 'Network.responseReceived' && event.params.response.status >= 400)
        .map((event) => `${event.params.response.status} ${event.params.response.url}`),
    ),
  ]
  const errors = events
    .filter((event) => event.method === 'Runtime.exceptionThrown')
    .map((event) => event.params.exceptionDetails.text || 'exception')
    .concat(
      events
        .filter((event) => event.method === 'Runtime.consoleAPICalled' && event.params.type === 'error')
        .map((event) => event.params.args.map((arg) => arg.value ?? arg.description).join(' ')),
    )
  return { failedRequests, errors }
}

// Login lewat form nyata.
await call('Page.navigate', { url: `${BASE}/login?x=${Date.now()}` })
await sleep(1200)
await evaluate(`(() => {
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
})()`)
await sleep(2400)
await evaluate(`localStorage.setItem('theme','light'); document.documentElement.classList.remove('dark')`)

let pass = 0
let fail = 0
const failures = []
function check(label, ok, detail = '') {
  if (ok) {
    pass++
    console.log(`  OK   ${label}`)
  } else {
    fail++
    failures.push(`${label}${detail ? `: ${detail}` : ''}`)
    console.log(`  GAGAL ${label}${detail ? ` — ${detail}` : ''}`)
  }
}

const state = await navigate('/admin/employee/pengelolaan')
await shot('employee-pengelolaan.png')
let problems = pageProblems()
check('halaman Pengelolaan Karyawan termuat', state.heading.includes('Pengelolaan Karyawan'), `judul "${state.heading}"`)
check('pita work base tampil', state.tabs >= 1, `tab=${state.tabs}`)
check('tabel manajemen berisi karyawan', state.rows > 0, `baris=${state.rows}`)
check('tanpa request gagal/console error', problems.failedRequests.length === 0 && problems.errors.length === 0,
  `${problems.failedRequests.join(', ')} ${problems.errors.join(' | ')}`)

// Buka modal pengakhiran dari aksi baris: tombol dropdown lalu pilih Resign.
const opened = await evaluate(`(() => {
  const button = document.querySelector('button[title="Pengakhiran masa kerja"]')
  if (!button) return ''
  button.click()
  return 'clicked'
})()`)
await sleep(300)
await evaluate(`(() => {
  const item = Array.from(document.querySelectorAll('.ui-pop.is-open .ui-menu__item')).find((node) => node.innerText.includes('Resign'))
  item?.click()
})()`)
await sleep(400)
const termTitle = await evaluate(`document.querySelector('.ui-modal.is-open .ui-modal__title')?.innerText || ''`)
await shot('employee-pengelolaan-modal.png')
check('modal pengakhiran terbuka', opened === 'clicked' && termTitle.includes('Pengakhiran'), `judul "${termTitle}"`)
await evaluate(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))`)
await sleep(300)

// Cari id karyawan pertama lewat API yang sama dengan sesi halaman.
const firstEmployeeID = await evaluate(`(async () => {
  const bases = await fetch('/api/v1/core/work-bases').then((r) => r.json())
  const baseID = bases?.data?.items?.[0]?.id
  if (!baseID) return null
  const result = await fetch('/api/v1/core/employees/management?work_base_id=' + baseID).then((r) => r.json())
  return result?.data?.[0]?.id ?? null
})()`)
check('ada karyawan untuk dibuka profilnya', Boolean(firstEmployeeID))

// Profil: tab Riwayat Pekerjaan dengan tombol pergerakan.
const profile = await navigate(`/admin/employee/daftar-karyawan/detail/${firstEmployeeID}?tab=riwayat`)
problems = pageProblems()
await shot('employee-pengelolaan-riwayat.png')
check('tab Riwayat Pekerjaan termuat', profile.heading.includes('Profil Karyawan') && profile.text.includes('Riwayat Pekerjaan'), `judul "${profile.heading}"`)
check('tombol pergerakan tersedia', profile.text.includes('Promosi') && profile.text.includes('Pengangkatan'))
check('profil tanpa request gagal/console error', problems.failedRequests.length === 0 && problems.errors.length === 0,
  `${problems.failedRequests.join(', ')} ${problems.errors.join(' | ')}`)

const movementOpened = await evaluate(`(() => {
  const button = Array.from(document.querySelectorAll('button')).find((item) => item.innerText.trim() === 'Promosi')
  if (!button) return ''
  button.click()
  return 'clicked'
})()`)
await sleep(400)
const movementTitle = await evaluate(`document.querySelector('.ui-modal.is-open .ui-modal__title')?.innerText || ''`)
check('modal pergerakan terbuka', movementOpened === 'clicked' && movementTitle.includes('Promosi'), `judul "${movementTitle}"`)

ws.close()
console.log(`\nHasil: ${pass} OK, ${fail} GAGAL`)
if (fail > 0) {
  for (const failure of failures) console.log(` - ${failure}`)
  process.exit(1)
}
