import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
async function setup(page) {
  const fixture = {
    authenticated: true, fail: '', writes: [], reads: 0, gate: null,
    courses: [
      { id: 1, course_name: 'CS168', edition_label: 'Spring 2025', source_url: 'https://example.com/cs168', progress: { percentage: 25, status: 'in_progress' } },
      { id: 2, course_name: 'Other', edition_label: '2026', source_url: 'https://example.com/other' },
    ],
    items: [{ id: 1, edition_id: 1, kind: 'lecture', title: 'Lecture one', status: 'not_started', position: 1 }, { id: 2, edition_id: 1, kind: 'project', title: 'Project one', status: 'in_progress', position: 2 }],
  }
  await page.route('**/api/**', async route => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    if (path === '/api/admin/session') return route.fulfill({ json: { authenticated: fixture.authenticated } })
    if (path === '/api/admin/login') {
      fixture.authenticated = true
      return route.fulfill({ json: { authenticated: true } })
    }
    if (path === '/api/admin/logout') {
      fixture.authenticated = false
      return route.fulfill({ json: { authenticated: false } })
    }
    if (path === '/api/course-editions') return route.fulfill({ json: fixture.courses })
    if (path === '/api/course-editions/1/items') {
      fixture.reads++
      return route.fulfill({ json: fixture.items })
    }
    if (path === '/api/course-editions/2/items') return route.fulfill({ json: [] })
    if (path === '/api/learning-items/1/status') {
      expect(request.method()).toBe('PATCH')
      const input = request.postDataJSON()
      expect(Object.keys(input)).toEqual(['status'])
      fixture.writes.push(input.status)
      if (fixture.gate) await fixture.gate
      if (fixture.fail === 'expired') {
        fixture.authenticated = false
        return route.fulfill({ status: 401, json: { error: 'unauthorized' } })
      }
      if (fixture.fail === 'network') return route.abort('failed')
      if (fixture.fail === 'server') return route.fulfill({ status: 500, json: { error: 'internal_error' } })
      if (fixture.fail === 'malformed') return route.fulfill({ json: { status: 'not_started' } })
      fixture.items[0].status = input.status
      fixture.courses[0].progress.percentage = input.status === 'completed' ? 75 : 25
      return route.fulfill({ json: { status: input.status } })
    }
    throw new Error(`Unexpected test request ${path}`)
  })
  await page.goto(`${origin}/studio/progress`)
  await expect(page.getByRole('group', { name: 'Lecture one', exact: true })).toBeVisible()
  return fixture
}

test('only Save writes; discard, public navigation and reload reflect confirmed state', async ({ page }) => {
  const fixture = await setup(page)
  const row = page.getByRole('group', { name: 'Lecture one', exact: true })
  await row.getByRole('combobox').selectOption('completed')
  await expect(row.locator('.status-badge')).toHaveText('未开始')
  expect(fixture.writes).toEqual([])
  await row.getByRole('button', { name: '撤销', exact: true }).click()
  await expect(row.getByRole('combobox')).toHaveValue('not_started')
  expect(fixture.writes).toEqual([])
  await row.getByRole('combobox').selectOption('completed')
  await row.getByRole('button', { name: '保存', exact: true }).press('Enter')
  await expect(row.getByRole('status')).toHaveText('已保存')
  await expect(row.locator('.status-badge')).toHaveText('已完成')
  expect(fixture.writes).toEqual(['completed'])
  expect(fixture.items[1].status).toBe('in_progress')
  await page.locator('a[href="/learning"]').first().click()
  await expect(page.locator('.course-progress strong')).toHaveText('75%')
  await page.getByRole('button', { name: '展开学习清单' }).first().click()
  await expect(page.locator('.item-list li').filter({ hasText: 'Lecture one' })).toContainText('已完成')
  expect(fixture.reads).toBe(1)
  await page.goto(`${origin}/studio/progress`)
  await expect(row.getByRole('combobox')).toHaveValue('completed')
  expect(fixture.reads).toBe(2)
})

test('failed saves preserve drafts and expired sessions can sign in then retry', async ({ page }) => {
  const fixture = await setup(page)
  const row = page.getByRole('group', { name: 'Lecture one', exact: true })
  await row.getByRole('combobox').selectOption('completed')
  for (const failure of ['server', 'malformed', 'network']) {
    fixture.fail = failure
    await row.getByRole('button', { name: '保存', exact: true }).click()
    await expect(row.getByRole('alert')).toContainText('暂时无法确认保存结果')
    await expect(row.getByRole('combobox')).toHaveValue('completed')
    await expect(row.locator('.status-badge')).toHaveText('未开始')
    expect(fixture.items[0].status).toBe('not_started')
  }
  fixture.fail = 'expired'
  await row.getByRole('button', { name: '保存', exact: true }).click()
  await expect(row.getByRole('alert')).toContainText('登录已失效')
  await expect(row.getByRole('combobox')).toBeDisabled()
  await page.getByLabel('管理员密码').fill('sample')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(row.getByRole('combobox')).toBeEnabled()
  await expect(row.getByRole('combobox')).toHaveValue('completed')
  fixture.fail = ''
  await row.getByRole('button', { name: '保存', exact: true }).click()
  await expect(row.getByRole('status')).toHaveText('已保存')
})

test('pending saves cannot duplicate or switch courses; leaving and switching protect drafts', async ({ page }) => {
  const fixture = await setup(page)
  const row = page.getByRole('group', { name: 'Lecture one', exact: true })
  const courses = page.getByLabel('选择课程版本')
  await row.getByRole('combobox').selectOption('completed')
  page.once('dialog', dialog => dialog.dismiss())
  await courses.selectOption('2')
  await expect(courses).toHaveValue('1')
  await expect(row.getByRole('combobox')).toHaveValue('completed')
  page.once('dialog', dialog => dialog.dismiss())
  await page.getByRole('link', { name: '返回首页' }).click()
  await expect(page).toHaveURL(`${origin}/studio/progress`)
  let release
  fixture.gate = new Promise(resolve => { release = resolve })
  await row.getByRole('button', { name: '保存', exact: true }).click()
  await expect(row.getByRole('button', { name: '保存中…', exact: true })).toBeDisabled()
  await expect(courses).toBeDisabled()
  await expect(page.getByRole('button', { name: '退出登录', exact: true })).toBeDisabled()
  release()
  await expect(row.getByRole('status')).toHaveText('已保存')
  expect(fixture.writes).toHaveLength(1)
  await row.getByRole('combobox').selectOption('not_started')
  page.once('dialog', dialog => dialog.accept())
  await courses.selectOption('2')
  await expect(page.getByRole('heading', { name: '暂无学习项' })).toBeVisible()
  expect(fixture.writes).toHaveLength(1)
})

test('editor fits narrow screens and logout locks drafts until sign-in', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await setup(page)
  const row = page.getByRole('group', { name: 'Lecture one', exact: true })
  await row.getByRole('combobox').selectOption('completed')
  for (let i = 0; i < 2; i++) {
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    await page.getByRole('button', { name: /当前.*切换到/ }).click()
  }
  await page.getByRole('button', { name: '退出登录', exact: true }).click()
  await expect(row.getByRole('combobox')).toBeDisabled()
  await expect(row.getByRole('combobox')).toHaveValue('completed')
  await page.getByLabel('管理员密码').fill('sample')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(row.getByRole('combobox')).toBeEnabled()
  await row.getByRole('button', { name: '撤销', exact: true }).click()
})
