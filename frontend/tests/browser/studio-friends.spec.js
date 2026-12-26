import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
const admin = '**/api/admin/friends'
const entry = {
  id: 5, name: '纸船', url: 'https://paper.example/blog/', friend_url: null, icon_url: null,
  site_key: 'paper.example/blog', source: 'admin', status: 'approved', version: 1,
  created_at: '2026-12-18T12:00:00Z', updated_at: '2026-12-18T12:00:00Z', expires_at: null,
}
const pending = {
  ...entry, source: 'visitor', status: 'pending', version: 3,
  friend_url: 'https://PAPER.example.:443/links', expires_at: '2026-12-25T12:00:00Z',
}
const hidden = { ...entry, id: 2, status: 'disabled', version: 4 }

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

test('deletion requires confirmation and removes only the selected hidden record', async ({ page }) => {
  const rows = [entry, { ...pending, id: 4, url: 'https://other.example/', site_key: 'other.example' },
    { ...entry, id: 3, status: 'rejected' }, hidden]
  const writes = []
  let release
  const saving = new Promise(resolve => { release = resolve })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  await page.route(admin, route => route.fulfill({ json: rows }))
  await page.route(admin + '/*', async route => {
    const request = route.request()
    writes.push([request.method(), new URL(request.url()).pathname, request.postDataJSON()])
    await saving
    await route.fulfill({ json: hidden })
  })
  await page.goto(origin + '/studio/friends')
  const filter = page.getByLabel('按状态筛选')
  const remove = page.getByRole('button', { name: '删除', exact: true })
  const confirm = page.getByRole('button', { name: '确认删除' })
  await expect(remove).toHaveCount(1)
  await page.getByLabel('网站昵称').fill('未发布的草稿')
  await remove.click()
  const panel = page.locator('.friend-review-confirm')
  await expect(panel).toBeFocused()
  await expect(panel).toContainText('#2')
  await expect(panel).toContainText(hidden.url)
  await expect(panel).toContainText('无法撤销')
  await page.keyboard.press('Escape')
  await expect(remove).toBeFocused()
  await remove.click()
  await page.getByRole('button', { name: '取消' }).click()
  await expect(remove).toBeFocused()
  await remove.click()
  await filter.selectOption('disabled')
  await expect(confirm).toHaveCount(0)
  expect(writes).toEqual([])
  await remove.click()
  await confirm.click()
  await expect(filter).toBeDisabled()
  await expect(page.getByRole('button', { name: '退出登录' })).toBeDisabled()
  await expect(confirm).toHaveCount(0)
  release()
  await expect(page.getByText('友链已永久删除。')).toBeFocused()
  await expect(page.getByText('此状态下没有记录')).toBeVisible()
  await expect(filter.locator('option:checked')).toHaveText('已下架 · 0')
  await filter.selectOption('all')
  await expect(filter.locator('option:checked')).toHaveText('全部 · 3')
  await expect(page.locator('.friend-records')).toContainText('#5 · v1')
  await expect(page.locator('.friend-queue')).toContainText('待审核 1')
  await expect(page.getByLabel('网站昵称')).toHaveValue('未发布的草稿')
  expect(writes).toEqual([['PATCH', '/api/admin/friends/2', { action: 'delete', version: 4 }]])
})

test('a failed or ambiguous deletion refreshes without retrying, even on a narrow screen', async ({ page }) => {
  let rows = [{ ...hidden, url: 'https://paper.example/' + 'x'.repeat(120) }]
  const writes = []
  await page.setViewportSize({ width: 320, height: 750 })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  await page.route(admin, route => route.fulfill({ json: rows }))
  await page.route(admin + '/2', route => {
    writes.push(route.request().postDataJSON())
    if (writes.length === 1) {
      rows[0].version = 6
      return route.fulfill({ status: 409, json: { error: 'friend_link_conflict' } })
    }
    if (writes.length === 2) return route.fulfill({ json: { ...rows[0], version: 7 } })
    rows = []
    return route.fulfill({ status: 404, json: { error: 'friend_link_not_found' } })
  })
  await page.goto(origin + '/studio/friends')
  await page.getByRole('button', { name: '切换到英文' }).click()
  const remove = page.getByRole('button', { name: 'Delete', exact: true })
  const confirm = page.getByRole('button', { name: 'Delete permanently' })
  for (const message of ['status or version changed', 'Could not confirm', 'no longer exists']) {
    await remove.click()
    await expect(page.locator('.friend-review-confirm')).toContainText('cannot be undone')
    await expect(confirm).toBeInViewport({ ratio: 0.95 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    await confirm.click()
    await expect(page.getByRole('alert')).toContainText(message)
    await expect(confirm).toHaveCount(0)
    await expect(page.getByText('Friend link permanently deleted.')).toHaveCount(0)
  }
  await expect(page.getByText('No friend links yet')).toBeVisible()
  expect(writes).toEqual([4, 6, 6].map(version => ({ action: 'delete', version })))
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

test('reviewing pending requests needs confirmation and only writes the selected ID, action and version', async ({ page }) => {
  const rows = [
    { ...pending },
    { ...pending, id: 4, name: '海岛', url: 'https://island.example', site_key: 'island.example', friend_url: 'https://links.island.example' },
  ]
  const writes = []
  let release
  const saving = new Promise(resolve => { release = resolve })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  await page.route(admin, route => route.fulfill({ json: rows }))
  await page.route(admin + '/*', async route => {
    const request = route.request()
    const id = Number(request.url().split('/').pop())
    const body = request.postDataJSON()
    writes.push({ id, method: request.method(), body })
    if (body.action === 'approve') await saving
    const row = rows.find(link => link.id === id)
    Object.assign(row, { status: body.action === 'approve' ? 'approved' : 'rejected', version: row.version + 1, expires_at: null })
    await route.fulfill({ json: row })
  })

  await page.goto(origin + '/studio/friends')
  const queue = page.locator('.friend-queue')
  const filter = page.getByLabel('按状态筛选')
  const paper = page.getByRole('listitem').filter({ hasText: '纸船' })
  const island = page.getByRole('listitem').filter({ hasText: '海岛' })
  await expect(queue).toContainText('待审核 2')
  await expect(paper).not.toContainText('主机名不同')
  await expect(island).toContainText('主机名不同')
  await island.getByRole('button', { name: '通过' }).click()
  await expect(island).toContainText('能打开本站首页')
  await island.getByRole('button', { name: '取消' }).click()
  await paper.getByRole('button', { name: '拒绝' }).click()
  await page.keyboard.press('Escape')
  await expect(paper.getByRole('button', { name: '拒绝' })).toBeFocused()
  await paper.getByRole('button', { name: '拒绝' }).click()
  await filter.selectOption('approved')
  await queue.click()
  await expect(filter).toHaveValue('pending')
  await expect(page.getByRole('button', { name: '确认拒绝' })).toHaveCount(0)
  expect(writes).toEqual([])
  await paper.getByRole('button', { name: '通过' }).click()
  await paper.getByRole('button', { name: '确认发布' }).click()
  await expect(island.getByRole('button', { name: '拒绝' })).toBeDisabled()
  await expect(page.getByRole('button', { name: '退出登录' })).toBeDisabled()
  release()
  await expect(queue).toContainText('待审核 1')
  await expect(paper).toHaveCount(0)
  await expect(page.getByRole('status').filter({ hasText: '已通过申请' })).toBeVisible()
  await island.getByRole('button', { name: '拒绝' }).click()
  await island.getByRole('button', { name: '确认拒绝' }).click()
  await expect(page.getByRole('status').filter({ hasText: '已拒绝这条申请' })).toBeVisible()
  await expect(queue).toContainText('待审核 0')
  await queue.click()
  await expect(filter).toHaveValue('all')
  await expect(paper).toContainText('已发布')
  await expect(paper).toContainText('v4')
  await expect(island).toContainText('已拒绝')
  await expect(island.getByRole('button')).toHaveCount(0)
  await expect(page.locator('.friend-records time')).toHaveCount(0)
  expect(writes).toEqual([
    { id: 5, method: 'PATCH', body: { action: 'approve', version: 3 } },
    { id: 4, method: 'PATCH', body: { action: 'reject', version: 3 } },
  ])
})

test('an expired or cleaned request refreshes the review list without retrying the decision', async ({ page }) => {
  let rows = [pending, { ...pending, id: 4, name: '海岛', url: 'https://island.example', site_key: 'island.example' }]
  const actions = []
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  await page.route(admin, route => route.fulfill({ json: rows }))
  await page.route(admin + '/*', route => {
    actions.push(route.request().postDataJSON().action)
    rows = rows.slice(1)
    return rows.length
      ? route.fulfill({ status: 409, json: { error: 'friend_link_conflict' } })
      : route.fulfill({ status: 404, json: { error: 'friend_link_not_found' } })
  })
  await page.goto(origin + '/studio/friends')
  const first = page.locator('.friend-records li').first()
  await first.getByRole('button', { name: '通过' }).click()
  await first.getByRole('button', { name: '确认发布' }).click()
  await expect(page.getByRole('alert')).toContainText('申请已过期或记录已变化')
  await expect(first).toContainText('海岛')
  await first.getByRole('button', { name: '拒绝' }).click()
  await first.getByRole('button', { name: '确认拒绝' }).click()
  await expect(page.getByRole('alert')).toContainText('已不存在')
  await expect(page.getByText('暂无友链记录')).toBeVisible()
  expect(actions).toEqual(['approve', 'reject'])
})

test('admin list and preview never load unreviewed icons, drafts survive an expired session on mobile', async ({ page }) => {
  let authenticated = true
  const row = {
    ...pending, name: '<img src=x>', icon_url: 'https://assets.example/icon.png',
    friend_url: 'https://links.paper.example/' + 'x'.repeat(250),
  }
  const external = []
  await page.route('https://**', route => { external.push(route.request().url()); return route.abort() })
  await page.setViewportSize({ width: 320, height: 750 })
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated } }))
  await page.route('**/api/admin/login', route => { authenticated = true; return route.fulfill({ json: { authenticated } }) })
  await page.route(admin, route => route.fulfill({ json: [row] }))
  await page.route(admin + '/5', route => {
    authenticated = false
    return route.fulfill({ status: 401, json: { error: 'unauthorized' } })
  })
  await page.goto(origin + '/studio/friends')
  const list = page.locator('.friend-records')
  await expect(list).toContainText(row.name)
  await expect(list).toContainText('审核截止')
  await expect(list.locator('img')).toHaveCount(0)
  await expect(list.getByRole('link').last()).toHaveAttribute('rel', 'noopener noreferrer')
  await page.getByLabel('网站昵称').fill('另一条')
  await page.getByLabel('博客主页').fill('https://second.example/')
  page.once('dialog', dialog => dialog.dismiss())
  await page.getByRole('link', { name: '展示项目' }).click()
  await expect(page).toHaveURL(origin + '/studio/friends')
  await list.getByRole('button', { name: '通过' }).click()
  await list.getByRole('button', { name: '确认发布' }).click()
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
  await list.getByRole('button', { name: 'Reject' }).click()
  await expect(list.getByRole('button', { name: 'Confirm rejection' })).toBeInViewport({ ratio: 0.95 })
  await expect(list).toContainText('The hostnames differ')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  expect(external).toEqual([])
})

test('mock studio explains API mode and sends no friend or authentication requests', async ({ page }) => {
  const api = []
  page.on('request', request => { if (request.url().includes('/api/')) api.push(request.url()) })
  await page.goto('/studio/friends')
  await expect(page.getByRole('status')).toContainText('API 模式')
  await expect(page.getByRole('button', { name: '直接发布' })).toHaveCount(0)
  expect(api).toEqual([])
})
