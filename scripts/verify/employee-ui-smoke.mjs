// Smoke UI modul Karyawan — item 1 (Daftar Karyawan).
//
// Membuka halaman daftar, papan penempatan, profil, tambah, ubah, dan impor.
// Memastikan halaman termuat, tidak ada console error, dan tidak ada request
// gagal. Screenshot disimpan ke docs/screenshots.
//
// Prasyarat: API berjalan, web/dist terbaru, Edge/Chrome headless di :9222.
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
    boardColumns: document.querySelectorAll('.dom-board__col').length,
    steps: document.querySelectorAll('.ui-step').length,
    kv: document.querySelectorAll('.dom-kv__item').length,
    text: document.body.innerText.slice(0, 800),
  }))()`)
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

const checks = [
  {
    path: '/admin/employee/daftar-karyawan',
    expected: 'Daftar Karyawan',
    shot: 'employee-daftar-karyawan.png',
    verify: (state) => state.rows > 0 && state.tabs >= 2,
    verifyText: 'baris tabel & pita tab',
  },
  {
    path: '/admin/employee/daftar-karyawan?tab=placement',
    expected: 'Daftar Karyawan',
    shot: 'employee-penempatan.png',
    verify: (state) => state.boardColumns >= 2,
    verifyText: 'kolom papan penempatan',
  },
  {
    path: '/admin/employee/daftar-karyawan/tambah',
    expected: 'Tambah Karyawan',
    shot: 'employee-tambah.png',
    verify: (state) => state.steps === 4,
    verifyText: 'empat langkah wizard',
  },
  {
    path: '/admin/employee/daftar-karyawan/import',
    expected: 'Impor Karyawan',
    shot: 'employee-import.png',
    verify: (state) => state.text.includes('Unduh templat'),
    verifyText: 'tombol unduh templat',
  },
  {
    path: '/admin/employee/daftar-karyawan/detail/1',
    expected: 'Profil Karyawan',
    shot: 'employee-detail.png',
    verify: (state) => state.kv > 0 && state.tabs === 4,
    verifyText: 'rincian profil & empat tab',
  },
  {
    path: '/admin/employee/daftar-karyawan/1/ubah',
    expected: 'Ubah Karyawan',
    shot: 'employee-ubah.png',
    verify: (state) => state.text.includes('Kode karyawan'),
    verifyText: 'form identitas',
  },
]

let pass = 0
let fail = 0
const failures = []

for (const check of checks) {
  const state = await navigate(check.path)
  await shot(check.shot)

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

  const headingOK = state.heading.includes(check.expected)
  const verifyOK = check.verify(state)
  const clean = failedRequests.length === 0 && errors.length === 0

  if (headingOK && verifyOK && clean) {
    pass++
    console.log(`  OK   ${check.path} — ${check.verifyText}`)
  } else {
    fail++
    const detail = [
      !headingOK ? `judul "${state.heading}" ≠ "${check.expected}"` : '',
      !verifyOK ? `${check.verifyText} tidak terpenuhi` : '',
      failedRequests.length ? `request gagal: ${failedRequests.join(', ')}` : '',
      errors.length ? `console: ${errors.join(' | ')}` : '',
    ]
      .filter(Boolean)
      .join('; ')
    failures.push(`${check.path}: ${detail}`)
    console.log(`  GAGAL ${check.path} — ${detail}`)
  }
}

ws.close()
console.log(`\nHasil: ${pass} OK, ${fail} GAGAL`)
if (fail > 0) {
  for (const failure of failures) console.log(` - ${failure}`)
  process.exit(1)
}
