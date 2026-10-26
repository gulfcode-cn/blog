import { defineConfig } from '@playwright/test'

// Keep local readiness checks off shell HTTP proxies without changing system settings.
const localBypass = [process.env.NO_PROXY, process.env.no_proxy, '127.0.0.1', 'localhost', '::1'].filter(Boolean).join(',')
process.env.NO_PROXY = localBypass
process.env.no_proxy = localBypass
const previewPort = process.env.PLAYWRIGHT_PORT || '5173'
const apiPort = process.env.PLAYWRIGHT_API_PORT || '5174'

export default defineConfig({
  testDir: './tests/browser',
  fullyParallel: false,
  workers: 1,
  timeout: 30000,
  use: { baseURL: `http://127.0.0.1:${previewPort}`, browserName: 'chromium', trace: 'retain-on-failure' },
  webServer: [
    { command: `npm run dev -- --port ${previewPort}`, url: `http://127.0.0.1:${previewPort}`, reuseExistingServer: false, env: { VITE_DATA_SOURCE: 'mock' } },
    { command: `npm run dev -- --port ${apiPort}`, url: `http://127.0.0.1:${apiPort}`, reuseExistingServer: false, env: { VITE_DATA_SOURCE: 'api' } },
  ],
})
