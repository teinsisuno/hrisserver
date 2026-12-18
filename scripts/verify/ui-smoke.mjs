// Smoke test UI lewat Chrome DevTools Protocol.
//
// Login memakai form nyata, lalu memeriksa dashboard: judul, KPI, panel,
// jumlah baris tabel, toggle engine, dan error konsol. Screenshot terang &
// gelap disimpan ke docs/screenshots.
//
// Prasyarat:
//   1. API berjalan (cd api && go run ./cmd/server)
//   2. web/dist sudah dibangun (cd web && npm run build)
//   3. Chrome headless dengan --remote-debugging-port=9222
//
// Contoh:
//   chrome --headless=new --remote-debugging-port=9222 --user-data-dir=tmp/chrome about:blank
//   node scripts/verify/ui-smoke.mjs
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
  height: 1400,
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
    throw new Error(result.exceptionDetails.text || 'evaluate gagal')
  }
  return result.result.value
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

// 1. Halaman login
await call('Page.navigate', { url: `${BASE}/login?x=${Date.now()}` })
await sleep(1400)
await setTheme('light')
await shot('login.png')
const loginTitle = await evaluate('document.querySelector(".auth__title")?.textContent || ""')

// 2. Login lewat form nyata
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

await sleep(2600)

const state = await evaluate(`(() => ({
  path: location.pathname,
  heading: document.querySelector('.ui-page-title')?.innerText || '',
  kpi: [...document.querySelectorAll('.ui-stat-card__label')].map((el) => el.innerText),
  kpiValues: [...document.querySelectorAll('.ui-stat-card__value')].map((el) => el.innerText),
  cards: [...document.querySelectorAll('.ui-card-head__title')].map((el) => el.innerText.trim()),
  auditRows: document.querySelectorAll('.ui-table tbody tr').length,
  sidebar: [...document.querySelectorAll('.ui-nav__item-text')].map((el) => el.innerText),
  hasEngineToggle: Boolean(document.querySelector('.engine-toggle')),
  overflowCards: [...document.querySelectorAll('.ui-card')].filter((el) => el.scrollHeight > el.clientHeight + 2).length,
}))()`)

await setTheme('light')
await shot('dashboard-light.png')
await setTheme('dark')
await shot('dashboard-dark.png')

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

const result = { loginTitle, submitted, state, failedRequests, errors }
console.log(JSON.stringify(result, null, 2))

const ok =
  submitted &&
  state.path === '/admin/dashboard' &&
  state.kpi.length === 4 &&
  state.auditRows > 0 &&
  state.hasEngineToggle &&
  state.overflowCards === 0 &&
  failedRequests.length === 0 &&
  errors.length === 0

ws.close()
if (!ok) {
  console.error('\nSMOKE UI GAGAL')
  process.exit(1)
}
console.log('\nSMOKE UI LOLOS')
