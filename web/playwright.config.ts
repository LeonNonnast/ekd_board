import { defineConfig } from '@playwright/test'
export default defineConfig({ testDir: './e2e', use: { baseURL: 'http://127.0.0.1:18080', locale: 'de-DE' }, webServer: { command: '../bin/server', port: 18080, env: { APP_ENV: 'test', PORT: '18080', DATABASE_URL: '' } } })
