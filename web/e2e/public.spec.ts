import { test, expect } from '@playwright/test'
test('landing, language, login and draft legal pages', async ({ page }) => {
 const errors: string[] = []
 page.on('pageerror', error => errors.push(error.message))
 await page.goto('/')
 await expect(page.getByRole('heading', { level: 1 })).toHaveText('Verstehe, wohin deine Energie fließt.')
 await page.getByLabel('Sprache').selectOption('en')
 await expect(page.locator('html')).toHaveAttribute('lang', 'en')
 await expect(page.getByRole('heading', { level: 1 })).toHaveText('Understand where your energy goes.')
 await page.getByRole('link', { name: 'Sign in', exact: true }).first().click()
 await expect(page.getByRole('heading', { level: 1 })).toHaveText('Sign-in coming soon')
 await expect(page.getByLabel('API key', { exact: true })).toBeDisabled()
 await page.getByRole('link', { name: 'Legal notice', exact: true }).click()
 await expect(page.getByText('Draft – pending legal approval')).toBeVisible()
 await page.getByRole('link', { name: 'Privacy', exact: true }).click()
 await expect(page.getByText('Draft – pending legal approval')).toBeVisible()
 expect(errors).toEqual([])
})
test('reduced motion, dark mobile, local assets and no API requests', async ({ page }) => {
 await page.emulateMedia({ reducedMotion: 'reduce', colorScheme: 'dark' })
 await page.setViewportSize({ width: 375, height: 812 })
 const requests: string[] = []
 page.on('request', request => requests.push(request.url()))
 await page.goto('/')
 await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
 await page.getByRole('contentinfo').scrollIntoViewIfNeeded()
 expect(requests.every(url => url.startsWith('http://127.0.0.1:18080/'))).toBe(true)
 expect(requests.some(url => /\/v1\/|gsap-|ScrollTrigger-|animation-/.test(url))).toBe(false)
 expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
 await expect(page.context().cookies()).resolves.toEqual([])
})
test('login direct load never loads GSAP', async ({ page }) => {
 const requests: string[] = []
 page.on('request', request => requests.push(request.url()))
 await page.goto('/app/login')
 await expect(page.getByRole('heading', { level: 1 })).toHaveText('Anmeldung folgt')
 expect(requests.some(url => /gsap-|ScrollTrigger-|animation-/.test(url))).toBe(false)
})
