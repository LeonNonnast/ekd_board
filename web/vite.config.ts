import { defineConfig } from 'vitest/config'
import { publicOffline } from './pwa.mjs'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
export default defineConfig({ plugins: [vue(), tailwindcss(), publicOffline()], build: { outDir: '../internal/webembed/dist', emptyOutDir: true }, test: { environment: 'jsdom', setupFiles: ['./src/test-setup.ts'], include: ['src/**/*.test.ts'] } })
