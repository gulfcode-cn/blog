import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
const course = {
  course_name: 'Computer Science Lab',
  edition_label: 'Spring 2026',
  source_url: 'https://example.org/courses/spring-2026/',
}
const reviewNote = '[lab-1] 已确认实验标题，官方资料链接待核对。'
const plan = {
  format_version: 1,
  ...course,
  groups: [{ key: 'project', title: 'Course Project' }],
  items: [
    { key: 'lab-1', kind: 'lab', title: 'Lab 1', source_url: '', group_key: '' },
    { key: 'project-1a', kind: 'project', title: 'Project Part A', source_url: `${course.source_url}project/a`, group_key: 'project' },
    { key: 'project-1b', kind: 'project', title: 'Project Part B', source_url: `${course.source_url}project/b`, group_key: 'project' },
  ],
  review_notes: [reviewNote],
}
const manuscript = Buffer.from(`\n${JSON.stringify(plan, null, 2)}\n`)
const file = { name: 'spring-2026.json', mimeType: 'application/json', buffer: manuscript }

async function startStudio(page, { authenticated = true, exists = false, rejection } = {}) {
  let signedIn = authenticated
  const editions = exists ? [{ id: 42, ...course }] : []
  const writes = []
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: signedIn } }))
  await page.route('**/api/admin/login', async route => {
    expect(route.request().method()).toBe('POST')
    expect(route.request().postDataJSON()).toEqual({ password: 'test-password' })
    signedIn = true
    await route.fulfill({
      json: { authenticated: true },
      headers: { 'set-cookie': 'admin_session=test-cookie; Path=/; HttpOnly; SameSite=Strict' },
    })
  })
  await page.route('**/api/course-editions', route => route.fulfill({ json: editions }))
  await page.route('**/api/course-editions/42/items', route => route.fulfill({
    json: [{ id: 3, edition_id: 42, kind: 'lab', title: 'Lab 1', status: 'not_started' }],
  }))
  await page.route('**/api/course-imports', async route => {
    const request = route.request()
    expect(request.method()).toBe('POST')
    expect(request.headers()['content-type']).toBe('application/json')
    writes.push({ body: request.postDataBuffer(), cookie: await request.headerValue('cookie') })
    if (rejection) return route.fulfill({ status: 400, json: rejection })
    editions.push({ id: 42, ...course })
    await route.fulfill({ json: { import: 'created' } })
  })
  await page.goto(`${origin}/studio/import`)
  return { writes, input: page.locator('input[type="file"]'), confirm: page.getByRole('button', { name: '确认导入', exact: true }) }
}

test('authenticated course import previews without writing and uploads the original file only on confirmation', async ({ page }) => {
  const { writes, input, confirm } = await startStudio(page, { authenticated: false })
  await expect(page.getByLabel('管理员密码')).toBeVisible()
  await expect(confirm).toBeHidden()
  await page.getByLabel('管理员密码').fill('test-password')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await input.setInputFiles(file)
  await expect(page.getByText(course.course_name, { exact: true }).first()).toBeVisible()
  await expect(page.getByText(course.edition_label, { exact: true }).first()).toBeVisible()
  await expect(page.getByText(course.source_url, { exact: true }).first()).toBeVisible()
  await expect(page.getByText('Course Project', { exact: true }).first()).toBeVisible()
  await expect(page.getByText(/项目实践\s*2/).first()).toBeVisible()
  await expect(page.getByText(reviewNote)).toBeVisible()
  expect(writes).toEqual([])
  await page.getByRole('button', { name: /^取消/ }).click()
  await expect(confirm).toBeHidden()
  expect(writes).toEqual([])

  await input.setInputFiles(file)
  await confirm.press('Enter')
  await expect(page.getByText('课程已导入', { exact: true })).toBeVisible()
  expect(writes).toEqual([{ body: manuscript, cookie: 'admin_session=test-cookie' }])
  await page.getByRole('link', { name: '查看 Learning', exact: true }).click()
  await expect(page).toHaveURL(`${origin}/learning`)
  const card = page.locator('.course-card').filter({ hasText: course.course_name })
  await expect(card).toBeVisible()
  await card.getByRole('button', { name: '展开学习清单' }).click()
  await expect(card.locator('.item-list li').filter({ hasText: 'Lab 1' })).toContainText('未开始')
})

test('a file picked during the focus-triggered session check is previewed without unlocking writes', async ({ page }) => {
  const { writes, confirm } = await startStudio(page)
  const [chooser] = await Promise.all([
    page.waitForEvent('filechooser'),
    page.locator('.course-file-picker button').click(),
  ])
  let finishCheck
  const checkPending = new Promise(resolve => { finishCheck = resolve })
  await page.route('**/api/admin/session', async route => {
    await checkPending
    await route.fulfill({ json: { authenticated: true } })
  })

  try {
    await page.evaluate(() => window.dispatchEvent(new Event('focus')))
    await expect(page.locator('.studio-auth-status')).toHaveText('正在确认登录状态…')
    await chooser.setFiles(file)
    const title = page.getByRole('heading', { name: course.course_name, exact: true })
    await expect(title).toBeVisible({ timeout: 3000 })
    await expect(title).toBeFocused({ timeout: 3000 })
    await expect(confirm).toBeDisabled()
    expect(writes).toEqual([])
  } finally {
    finishCheck()
  }
  await expect(confirm).toBeEnabled()
})

test('an existing edition discovered on confirmation never sends an import request', async ({ page }) => {
  const { writes, input, confirm } = await startStudio(page, { exists: true })
  await input.setInputFiles(file)
  await expect(page.getByText(course.course_name, { exact: true }).first()).toBeVisible()
  await confirm.click()
  await expect(page.getByText(/已存在|已经存在/).first()).toBeVisible()
  expect(writes).toEqual([])
})

test('a Go validation rejection shows the field and leaves the selected plan available for review', async ({ page }) => {
  const rejection = { error: 'invalid_course_import', field: 'items[0].source_url', message: 'resource is unavailable' }
  const { writes, input, confirm } = await startStudio(page, { rejection })
  await input.setInputFiles(file)
  await confirm.click()
  await expect(page.getByRole('alert')).toContainText('items[0].source_url')
  await expect(page.getByRole('alert')).toContainText('resource is unavailable')
  await expect(page.getByText(course.course_name, { exact: true }).first()).toBeVisible()
  await expect(page.getByText('课程已导入', { exact: true })).toBeHidden()
  expect(writes).toHaveLength(1)
})
