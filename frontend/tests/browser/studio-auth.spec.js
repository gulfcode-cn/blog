import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`

test.beforeEach(async ({ page }) => {
  await page.route('**/api/course-editions', route => route.fulfill({ json: [] }))
})

test('studio signs in, restores status on reload, signs out and clears password drafts', async ({ page }) => {
  let authenticated = false
  const writes = []
  await page.route('**/api/admin/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    if (path === '/api/admin/login') {
      writes.push(request.method())
      expect(request.method()).toBe('POST')
      expect(request.headers()['content-type']).toBe('application/json')
      if (request.postDataJSON().password !== ' sample password ') {
        await route.fulfill({ status: 401, json: { error: 'invalid_credentials' } })
        return
      }
      authenticated = true
    } else if (path === '/api/admin/logout') {
      expect(request.method()).toBe('POST')
      writes.push(request.method())
      authenticated = false
    } else {
      expect(path).toBe('/api/admin/session')
      expect(request.method()).toBe('GET')
    }
    await route.fulfill({ json: { authenticated } })
  })
  await page.goto(`${origin}/studio/progress`)
  const password = page.getByLabel('管理员密码')
  await password.fill('wrong')
  await password.press('Enter')
  await expect(page.getByRole('alert')).toHaveText('密码不正确，请重新输入。')
  await expect(password).toHaveValue('')
  await expect(password).toBeFocused()
  await password.fill(' sample password ')
  await password.press('Enter')
  await expect(page.locator('.studio-auth-status')).toHaveText('已登录')
  await expect(page.getByRole('button', { name: '退出登录', exact: true })).toBeFocused()
  await expect(password).toHaveCount(0)
  await page.reload()
  await expect(page.locator('.studio-auth-status')).toHaveText('已登录')
  await page.getByRole('button', { name: '退出登录', exact: true }).click()
  await expect(page.locator('.studio-auth-status')).toHaveText('未登录')
  await expect(password).toBeFocused()
  await page.reload()
  await expect(password).toHaveValue('')
  expect(writes).toHaveLength(3)
  const storage = await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } }))
  expect(storage).not.toContain('sample password')
  expect(storage).not.toMatch(/admin_session|authenticated/)
  await expect(page.getByRole('button', { name: '应用到本次预览' })).toHaveCount(0)
})

test('status failures remain unknown and logout failures never claim successful sign-out', async ({ page }) => {
  let statusFailure = true
  let authenticated = true
  let logoutFailure = true
  await page.route('**/api/admin/session', (route) => route.fulfill({ json: statusFailure ? { authenticated: 'false' } : { authenticated } }))
  await page.route('**/api/admin/logout', async (route) => {
    if (logoutFailure) return route.fulfill({ status: 500, json: { error: 'internal_error' } })
    authenticated = false
    await route.fulfill({ json: { authenticated } })
  })
  await page.goto(`${origin}/studio`)
  await expect(page.locator('.studio-auth-status')).toHaveText('暂时无法确认登录状态')
  await expect(page.getByLabel('管理员密码')).toHaveCount(0)
  await expect(page.getByRole('alert')).toContainText('返回的数据')
  statusFailure = false
  await page.getByRole('button', { name: '重试', exact: true }).click()
  await expect(page.locator('.studio-auth-status')).toHaveText('已登录')
  await page.getByRole('button', { name: '退出登录', exact: true }).click()
  await expect(page.locator('.studio-auth-status')).toHaveText('暂时无法确认登录状态')
  await expect(page.getByLabel('管理员密码')).toHaveCount(0)
  await page.getByRole('button', { name: '重试', exact: true }).click()
  await expect(page.locator('.studio-auth-status')).toHaveText('已登录')
  logoutFailure = false
  await page.getByRole('button', { name: '退出登录', exact: true }).click()
  await expect(page.getByLabel('管理员密码')).toBeVisible()
})

test('login submits once while pending and connection failures can be checked again', async ({ page }) => {
  let release
  let loginCount = 0
  const gate = new Promise(resolve => { release = resolve })
  await page.route('**/api/admin/session', (route) => route.fulfill({ json: { authenticated: false } }))
  await page.route('**/api/admin/login', async (route) => {
    loginCount++
    await gate
    await route.abort('failed')
  })
  await page.goto(`${origin}/studio`)
  await page.getByLabel('管理员密码').fill('sample')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page.getByRole('button', { name: '正在登录…', exact: true })).toBeDisabled()
  await page.locator('.studio-auth-form').evaluate(form => {
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  })
  release()
  await expect(page.locator('.studio-auth-status')).toHaveText('暂时无法确认登录状态')
  await expect(page.getByRole('alert')).toContainText('连接暂时不可用')
  await page.getByRole('button', { name: '重试', exact: true }).click()
  await expect(page.getByLabel('管理员密码')).toHaveValue('')
  expect(loginCount).toBe(1)
})

test('login fits narrow screens in both themes and demo mode makes no auth requests', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.route('**/api/admin/session', (route) => route.fulfill({ json: { authenticated: false } }))
  await page.goto(`${origin}/studio`)
  await expect(page.getByLabel('管理员密码')).toBeVisible()
  for (let i = 0; i < 2; i++) {
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    await page.getByRole('button', { name: /当前.*切换到/ }).click()
  }
  const authRequests = []
  page.on('request', request => { if (request.url().includes('/api/admin/')) authRequests.push(request.url()) })
  await page.goto('/studio/progress')
  await expect(page.getByLabel('管理员密码')).toHaveCount(0)
  await expect(page.getByRole('button', { name: '应用到本次预览' })).toBeVisible()
  expect(authRequests).toEqual([])
})
