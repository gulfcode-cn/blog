import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
const admin = '**/api/admin/friends'
const entry = {
  id: 5, name: '纸船', url: 'https://paper.example/blog/', friend_url: null, icon_url: null,
  site_key: 'paper.example/blog', source: 'admin', status: 'approved', version: 1,
  created_at: '2026-12-18T12:00:00Z', updated_at: '2026-12-18T12:00:00Z', expires_at: null,
}

test('friends use authenticated reads, preview privately and publish once, then change the returned version', async ({ page }) => {
  let authenticated = false
  let rows = []
  const writes = []
  let release
  const publishing = new Promise(resolve => { release = resolve })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated } }))
  await page.route('**/api/admin/login', route => { authenticated = true; return route.fulfill({ json: { authenticated } }) })
  await page.route(admin, async route => {
    expect(authenticated).toBe(true)
    if (route.request().method() === 'GET') return route.fulfill({ json: rows })
    expect(route.request().method()).toBe('POST')
    const data = route.request().postDataJSON()
    writes.push(data)
    await publishing
    rows = [{ ...entry, icon_url: data.icon_url }, { ...entry, id: 1, name: '旧记录', status: 'rejected', source: 'visitor' }]
    await route.fulfill({ status: 201, json: { update: true } })
  })
  await page.route(admin + '/5', route => {
    expect(route.request().method()).toBe('PATCH')
    const data = route.request().postDataJSON()
    writes.push(data)
    rows[0].version++
    rows[0].status = data.action === 'disable' ? 'disabled' : 'approved'
    if (data.action === 'restore') rows = [rows[0]]
    return route.fulfill({ json: rows[0] })
  })
  const external = []
  await page.route('https://**', route => { external.push(route.request().url()); return route.abort() })
  await page.goto(origin + '/studio/friends')
  await page.getByLabel('管理员密码').fill('sample')
  await expect(page.getByLabel('网站昵称')).toHaveCount(0)
  await page.getByLabel('管理员密码').press('Enter')
  await expect(page.getByText('暂无友链记录')).toBeVisible()
  const publish = page.getByRole('button', { name: '直接发布' })
  await page.getByLabel('网站昵称').fill('⛵'.repeat(31))
  await page.getByLabel('博客主页').fill(entry.url)
  await expect(publish).toBeDisabled()
  await page.getByLabel('网站昵称').fill('🛶'.repeat(30))
  await expect(publish).toBeEnabled()
  await page.getByLabel('博客主页').fill('https://a.example/' + '中'.repeat(677))
  await expect(publish).toBeDisabled()
  await page.getByLabel('博客主页').fill(entry.url)
  await page.getByLabel('网站昵称').fill(' 纸船 ')
  const icon = 'https://assets.example/icon.png'
  await page.getByLabel('图标地址').fill(icon)
  await expect(page.locator('.friend-preview')).toContainText(entry.url)
  await expect(page.locator('.friend-preview')).toContainText(icon)
  await publish.click()
  await expect(page.getByRole('button', { name: '退出登录' })).toBeDisabled()
  await page.locator('.friend-form').evaluate(form => form.requestSubmit())
  release()
  const list = page.locator('.friend-records')
  await expect(list).toContainText('已发布')
  await expect(page.getByLabel('网站昵称')).toHaveValue('')
  await list.getByRole('button', { name: '下架' }).click()
  await expect(list).toContainText('已下架')
  await page.getByLabel('按状态筛选').selectOption('approved')
  await expect(page.getByText('此状态下没有记录')).toBeVisible()
  await page.getByLabel('按状态筛选').selectOption('all')
  await list.getByRole('button', { name: '恢复' }).click()
  await expect(list).toContainText('v3')
  await expect(list).not.toContainText('旧记录')
  expect(writes).toEqual([
    { name: entry.name, url: entry.url, icon_url: icon, friend_url: '' },
    { action: 'disable', version: 1 },
    { action: 'restore', version: 2 },
  ])
  expect(external).toEqual([])
})

test('conflicts and lost responses prompt a fresh read without repeating a write', async ({ page }) => {
  const row = { ...entry }
  let count = 0
  let failRead = true
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  await page.route(admin, route => route.fulfill(failRead ? { status: 500, json: {} } : { json: [row] }))
  await page.route(admin + '/5', route => {
    expect(route.request().postDataJSON().version).toBe(row.version)
    count++
    if (count === 1) {
      row.status = 'disabled'
      row.version++
      return route.fulfill({ status: 409, json: { error: 'friend_link_conflict' } })
    }
    if (count === 2) return route.fulfill({ status: 409, json: { error: 'site_already_exists' } })
    row.status = 'approved'
    row.version++
    return route.abort()
  })
  await page.goto(origin + '/studio/friends')
  await expect(page.getByRole('alert')).toContainText('暂时无法读取')
  failRead = false
  await page.getByRole('button', { name: '重试' }).click()
  await page.getByRole('button', { name: '下架' }).click()
  await expect(page.getByRole('alert')).toContainText('状态或版本已变化')
  const restore = page.getByRole('button', { name: '恢复' })
  await restore.click()
  await expect(page.getByRole('alert')).toContainText('该站点已发布')
  await restore.click()
  await expect(page.getByRole('alert')).toContainText('无法确认')
  await expect(page.getByRole('button', { name: '下架' })).toBeEnabled()
  expect(count).toBe(3)
})

test('admin list and preview never load unreviewed icons, drafts survive an expired session on mobile', async ({ page }) => {
  let authenticated = true
  const pending = {
    ...entry, name: '<img src=x>', icon_url: 'https://assets.example/icon.png', source: 'visitor',
    status: 'pending', friend_url: 'https://links.paper.example/' + 'x'.repeat(250), expires_at: '2026-12-25T12:00:00Z',
  }
  await page.setViewportSize({ width: 320, height: 750 })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated } }))
  await page.route('**/api/admin/login', route => { authenticated = true; return route.fulfill({ json: { authenticated } }) })
  await page.route(admin, route => {
    if (route.request().method() === 'GET') return route.fulfill({ json: [pending] })
    authenticated = false
    return route.fulfill({ status: 401, json: { error: 'unauthorized' } })
  })
  await page.goto(origin + '/studio/friends')
  const list = page.locator('.friend-records')
  await expect(list).toContainText(pending.name)
  await expect(list).toContainText('审核截止')
  await expect(list.locator('img, button')).toHaveCount(0)
  await expect(list.getByRole('link').last()).toHaveAttribute('rel', 'noopener noreferrer')
  await page.getByLabel('网站昵称').fill('另一条')
  await page.getByLabel('博客主页').fill('https://second.example/')
  page.once('dialog', dialog => dialog.dismiss())
  await page.getByRole('link', { name: '展示项目' }).click()
  await expect(page).toHaveURL(origin + '/studio/friends')
  await page.getByRole('button', { name: '直接发布' }).click()
  await expect(list).toHaveCount(0)
  await expect(page.getByRole('alert')).toContainText('登录已失效')
  await page.getByLabel('管理员密码').fill('sample')
  await page.getByLabel('管理员密码').press('Enter')
  await expect(page.getByLabel('网站昵称')).toHaveValue('另一条')
  await expect(list).toContainText('待审核')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.getByRole('button', { name: '切换到英文' }).click()
  await page.locator('.theme-button').click()
  await expect(page.getByRole('button', { name: 'Publish' })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('mock studio explains API mode and sends no friend or authentication requests', async ({ page }) => {
  const api = []
  page.on('request', request => { if (request.url().includes('/api/')) api.push(request.url()) })
  await page.goto('/studio/friends')
  await expect(page.getByRole('status')).toContainText('API 模式')
  await expect(page.getByRole('button', { name: '直接发布' })).toHaveCount(0)
  expect(api).toEqual([])
})
