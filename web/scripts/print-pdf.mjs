#!/usr/bin/env node
// Saves the partner documents (/print/cenovnik, /print/partneri) as A4 PDFs
// with the local headless Chrome — to send by hand; the site's catalog PDF
// is made by the backend in Go (internal/pkg/catalogpdf).
//
//   npm run pdf                  # all documents from http://localhost:3000
//   npm run pdf -- partneri      # only some of them
//   PRINT_BASE_URL=http://localhost:3200 npm run pdf
//
// The dev server must be running (npm run dev): the production build answers
// 404 for these pages (server/middleware/privatePrint.js). Copies go to
// ../var/print/ (git-ignored).
import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const WEB_DIR = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const BASE_URL = (process.env.PRINT_BASE_URL || 'http://localhost:3000').replace(/\/$/, '')

// Headless Chrome/Chromium: $CHROME_PATH or the usual install locations.
const CHROME_CANDIDATES = [
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/Applications/Chromium.app/Contents/MacOS/Chromium',
  '/usr/bin/chromium-browser',
  '/usr/bin/chromium',
  '/usr/bin/google-chrome',
]

const RENDER_TIMEOUT_MS = 90_000

/** Path to Chrome: $CHROME_PATH or the usual install locations; null if none. */
function findChrome() {
  const list = [process.env.CHROME_PATH, ...CHROME_CANDIDATES].filter(Boolean)
  return list.find((p) => existsSync(p)) || null
}

/** Renders `url` to a PDF and returns it as a Buffer. */
async function renderPdf(url, { chrome = findChrome() } = {}) {
  if (!chrome) throw new Error('Chrome not found; set CHROME_PATH')
  const dir = mkdtempSync(join(tmpdir(), 'tomlights-pdf-'))
  const out = join(dir, 'out.pdf')
  const args = [
    '--headless=new',
    '--disable-gpu',
    '--no-first-run',
    '--hide-scrollbars',
    `--user-data-dir=${join(dir, 'profile')}`,
    '--no-pdf-header-footer',
    '--run-all-compositor-stages-before-draw',
    '--virtual-time-budget=30000',
    `--print-to-pdf=${out}`,
  ]
  // Linux machines without user namespaces cannot start Chromium's sandbox.
  if (process.platform === 'linux') args.push('--no-sandbox', '--disable-dev-shm-usage')
  args.push(url)

  try {
    await new Promise((resolve, reject) => {
      const child = spawn(chrome, args, { stdio: ['ignore', 'ignore', 'pipe'] })
      let stderr = ''
      const timer = setTimeout(() => child.kill('SIGKILL'), RENDER_TIMEOUT_MS)
      child.stderr.on('data', (d) => { stderr = (stderr + d).slice(-4000) })
      child.on('error', reject)
      child.on('close', (code) => {
        clearTimeout(timer)
        if (code === 0 && existsSync(out)) resolve()
        else reject(new Error(`chrome exited with ${code}: ${stderr}`))
      })
    })
    return readFileSync(out)
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
}

const DOCUMENTS = {
  cenovnik: { path: '/print/cenovnik', out: join(WEB_DIR, '../var/print/cenovnik.pdf') },
  partneri: { path: '/print/partneri', out: join(WEB_DIR, '../var/print/partnerski-program.pdf') },
}

async function print(chrome, name, doc) {
  const url = `${BASE_URL}${doc.path}`
  // Fail loudly on a broken page instead of printing an error screen.
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url}: HTTP ${res.status}`)

  mkdirSync(dirname(doc.out), { recursive: true })
  writeFileSync(doc.out, await renderPdf(url, { chrome }))
  const kb = Math.round(statSync(doc.out).size / 1024)
  console.log(`${name}: ${doc.out} (${kb} KB)`)
}

const names = process.argv.slice(2)
const selected = names.length ? names : Object.keys(DOCUMENTS)
const unknown = selected.filter((n) => !DOCUMENTS[n])
if (unknown.length) {
  console.error(`Unknown document(s): ${unknown.join(', ')}. Known: ${Object.keys(DOCUMENTS).join(', ')}`)
  process.exit(2)
}

const chrome = findChrome()
if (!chrome) {
  console.error('Chrome not found; set CHROME_PATH')
  process.exit(1)
}
for (const name of selected) {
  try {
    await print(chrome, name, DOCUMENTS[name])
  } catch (err) {
    console.error(`${name}: ${err.message}`)
    process.exitCode = 1
  }
}
