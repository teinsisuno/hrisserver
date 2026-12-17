// Smoke UI Modul Data Master.
//
// Membuka keenam halaman, memastikan halaman termuat, tidak ada console error,
// dan tidak ada request gagal. Screenshot disimpan ke docs/screenshots.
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

const BASE = process.env.BASE || `http://127.0.0.1:${envValue('APP_PORT', '8091')}`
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
  const result = await call('Runtime.evaluate', {
    expression,
    awaitPromise: true,
    returnByValue: true,
  })
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.text || 'evaluate gagal')
  return result.result.value
}

async function shot(name) {
  const { data } = await call('Page.captureScreenshot', { format: 'png' })
  writeFileSync(join(OUT, name), Buffer.from(data, 'base64'))
}

async function navigate(path) {
  events.length = 0
  await call('Page.navigate', { url: `${BASE}${path}?x=${Date.now()}` })
  await sleep(1600)
  return evaluate(`(() => ({
    path: location.pathname,
    heading: document.querySelector('.ui-page-title')?.innerText || '',
    empty: Boolean(document.querySelector('.ui-empty')),
    rows: document.querySelectorAll('.ui-table tbody tr').length,
    text: document.body.innerText.slice(0, 1200),
  }))()`)
}

// Login lewat form nyata.
await call('Page.navigate', { url: `${BASE}/login?x=${Date.now()}` })
await sleep(1200)
const submitted = await evaluate(`(() => {
  const setValue = (selector, value) => {
    const input = document.querySelector(selector)
    if (!input) return false
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set
    setter.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
    return true
  }
  const okEmail = setValue('#login-email', ${JSON.stringify(EMAIL)})
  const okPass = setValue('#login-password', ${JSON.stringify(PASSWORD)})
  document.querySelector('form')?.requestSubmit()
  return okEmail && okPass
})()`)
await sleep(2400)
await evaluate(`localStorage.setItem('theme','light'); document.documentElement.classList.remove('dark')`)

const pages = [
  { path: '/admin/organization/work-base', expected: 'Work Base', shot: 'master-work-base.png' },
  { path: '/admin/organization/titik-absen', expected: 'Titik Absen', shot: 'master-titik-absen.png' },
  { path: '/admin/organization/bagian', expected: 'Bagian', shot: 'master-bagian.png' },
  { path: '/admin/organization/jabatan', expected: 'Jabatan', shot: 'master-jabatan.png' },
  { path: '/admin/organization/golongan-gaji', expected: 'Golongan Gaji', shot: 'master-golongan-gaji.png' },
  { path: '/admin/schedule/kalender', expected: 'Kalender Kerja', shot: 'master-kalender.png' },
  { path: '/admin/schedule/kalender/2', expected: 'Kalender Kerja 2026', shot: 'master-kalender-detail.png' },
  { path: '/admin/master/referensi', expected: 'Referensi', shot: 'master-referensi.png' },
]

const results = []
for (const page of pages) {
  const state = await navigate(page.path)
  await shot(page.shot)
  const failedRequests = [
    ...new Set(
      events
        .filter(
          (event) =>
            event.method === 'Network.responseReceived' &&
            event.params.response.status >= 400,
        )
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
  results.push({ ...page, ...state, failedRequests, errors })
}

const sidebar = await evaluate(`[...document.querySelectorAll('.ui-nav__item-text')].map((el) => el.innerText)`)

// Uji form nyata: buat work base sementara lewat modal, lalu hapus lewat API.
const testCode = `UI-${Date.now().toString().slice(-6)}`
const testName = `Uji UI ${testCode}`
await navigate('/admin/organization/work-base')
const opened = await evaluate(`(() => {
  const button = [...document.querySelectorAll('button')].find((el) => el.innerText.trim() === 'Tambah work base')
  if (!button) return false
  button.click()
  return true
})()`)
await sleep(500)
const filled = await evaluate(`(() => {
  const set = (name, value) => {
    const el = document.querySelector('.ui-modal.is-open [name="' + name + '"]')
    if (!el) return false
    const proto = el.tagName === 'SELECT'
      ? HTMLSelectElement.prototype
      : el.tagName === 'TEXTAREA'
        ? HTMLTextAreaElement.prototype
        : HTMLInputElement.prototype
    Object.getOwnPropertyDescriptor(proto, 'value').set.call(el, value)
    el.dispatchEvent(new Event('input', { bubbles: true }))
    el.dispatchEvent(new Event('change', { bubbles: true }))
    return true
  }
  return ['code', 'name', 'timezone', 'sort_order'].every((name) => {
    const values = { code: ${JSON.stringify(testCode)}, name: ${JSON.stringify(testName)}, timezone: 'Asia/Jakarta', sort_order: '99' }
    return set(name, values[name])
  })
})()`)
await shot('master-work-base-form.png')
const submittedForm = await evaluate(`(() => {
  const button = [...document.querySelectorAll('.ui-modal.is-open button')].find((el) => el.innerText.trim() === 'Simpan work base')
  if (!button) return false
  button.click()
  return true
})()`)
await sleep(1400)
const formState = await evaluate(`(() => ({
  modalClosed: !document.querySelector('.ui-modal.is-open'),
  rowFound: document.body.innerText.includes(${JSON.stringify(testName)}),
}))()`)
const created = await evaluate(`fetch('/api/v1/core/organization/work-bases?search=${encodeURIComponent(testCode)}', { credentials: 'same-origin' })
  .then((response) => response.json())
  .then((payload) => (payload.data || []).find((row) => row.code === ${JSON.stringify(testCode)}) || null)`)
const deleted = created
  ? await evaluate(`fetch('/api/v1/core/organization/work-bases/${created.id}', { method: 'DELETE', credentials: 'same-origin' }).then((response) => response.status)`)
  : 0
await sleep(400)

const formFailedRequests = [
  ...new Set(
    events
      .filter(
        (event) =>
          event.method === 'Network.responseReceived' &&
          event.params.response.status >= 400,
      )
      .map((event) => `${event.params.response.status} ${event.params.response.url}`),
  ),
]
const formErrors = events
  .filter((event) => event.method === 'Runtime.exceptionThrown')
  .map((event) => event.params.exceptionDetails.text || 'exception')
  .concat(
    events
      .filter((event) => event.method === 'Runtime.consoleAPICalled' && event.params.type === 'error')
      .map((event) => event.params.args.map((arg) => arg.value ?? arg.description).join(' ')),
  )
const form = { opened, filled, submitted: submittedForm, ...formState, created: Boolean(created), deleted, failedRequests: formFailedRequests, errors: formErrors }

const normalized = results.map((item) => ({
  path: item.path,
  heading: item.heading,
  expected: item.expected,
  rows: item.rows,
  failedRequests: item.failedRequests,
  errors: item.errors,
}))

console.log(JSON.stringify({ submitted, sidebar, results: normalized, form }, null, 2))

const ok =
  submitted &&
  sidebar.some((label) => label.includes('Data Master')) &&
  results.every(
    (item) =>
      item.heading === item.expected &&
      item.failedRequests.length === 0 &&
      item.errors.length === 0,
  ) &&
  form.opened &&
  form.filled &&
  form.submitted &&
  form.modalClosed &&
  form.rowFound &&
  form.created &&
  form.deleted === 200 &&
  form.failedRequests.length === 0 &&
  form.errors.length === 0

ws.close()
if (!ok) {
  console.error('\nSMOKE UI DATA MASTER GAGAL')
  process.exit(1)
}
console.log('\nSMOKE UI DATA MASTER LOLOS')
