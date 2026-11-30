import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir: './e2e', workers: 1,
  use: { baseURL: 'https://127.0.0.1:18443', locale: 'de-DE', ignoreHTTPSErrors: true, launchOptions: {args:['--ignore-certificate-errors']} },
  webServer: { command: 'bash ../scripts/e2e-server.sh', url: 'https://127.0.0.1:18443/healthz', ignoreHTTPSErrors: true, timeout: 120000 },
})
