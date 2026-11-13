// Minimal browser smoke test. Requires a running MSM instance.
//   MSM_URL=http://127.0.0.1:25580 MSM_PASSWORD=... npm run test:e2e
import { chromium } from 'playwright-core'

const base = (process.env.MSM_URL || 'http://127.0.0.1:25580').replace(/\/$/, '')
const password = process.env.MSM_PASSWORD || ''
const executablePath = process.env.CHROMIUM_PATH || '/usr/bin/chromium'

const browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
const page = await browser.newPage({ viewport: { width: 1360, height: 900 } })
const errors = []
page.on('pageerror', (error) => errors.push(error.message))

try {
  await page.goto(base, { waitUntil: 'networkidle' })
  let url = page.url()

  if (url.endsWith('/setup')) {
    throw new Error('Web UI is not initialized; complete setup on the host first')
  }
  if (url.endsWith('/login')) {
    if (!password) throw new Error('login required; set MSM_PASSWORD')
    await page.fill('input[type=password]', password)
    await page.click('button[type=submit]')
    await page.waitForURL(base + '/', { timeout: 5000 })
    url = page.url()
  }

  if (!(await page.getByText('服务器', { exact: true }).first().isVisible())) {
    throw new Error('home page heading not found')
  }

  const first = page.locator('[role="link"]').first()
  await first.locator('.name').click()
  await page.waitForURL(/\/servers\/[^/]+\/dashboard/, { timeout: 5000 })
  if (!(await page.getByText('仪表盘', { exact: true }).first().isVisible())) {
    throw new Error('dashboard heading not found')
  }
  if (errors.length) throw new Error('page errors: ' + errors.join(' | '))
  console.log('smoke ok:', base)
} finally {
  await browser.close()
}
