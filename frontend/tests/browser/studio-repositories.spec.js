import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
const admin = '/api/admin/github/repositories'
const publicPath = '/api/github/repositories/gulfcode-cn'
const repo = { id: 21, name: 'compiler', html_url: 'https://github.com/gulfcode-cn/compiler', created_at: '2026-03-02T22:00:00Z', language: 'Go', description: null }

test('sync and selection use the signed-in list; a lost toggle response is reconciled by reading', async ({ page }) => {
  let rows = [], reads = 0, writes = 0, syncs = 0, session = false, failRead = false
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: session } }))
  await page.route('**/api/admin/login', route => { session = true; return route.fulfill({ json: { authenticated: true } }) })
  await page.route(`**${admin}`, route => {
    reads++
    return route.fulfill(failRead ? { status: 500, json: {} } : { json: rows })
  })
  await page.route(`**${publicPath}/sync`, route => {
    expect(route.request().method()).toBe('POST')
    syncs++
    if (syncs > 1) return route.fulfill({ status: 500, json: { error: 'internal_error' } })
    rows = [{ ...repo, selected: false }]
    return route.fulfill({ json: { synced: true } })
  })
  await page.route('**/api/github/repositories/select/21', route => {
    expect(route.request().method()).toBe('PATCH')
    writes++
    if (writes === 3) {
      session = false
      return route.fulfill({ status: 401, json: { error: 'unauthorized' } })
    }
    rows[0].selected = !rows[0].selected
    if (writes === 1) return route.abort('failed')
    failRead = true
    return route.fulfill({ json: { selected_status_changed: true } })
  })
  await page.goto(`${origin}/studio/projects`)
  await page.getByLabel('管理员密码').fill('temporary')
  expect(reads).toBe(0)
  await page.getByLabel('管理员密码').press('Enter')
  await expect(page.getByText('暂无可选仓库')).toBeVisible()
  await page.getByRole('button', { name: '同步公开仓库' }).click()
  const choice = page.getByRole('checkbox', { name: repo.name })
  await expect(choice).toBeEnabled()
  await choice.focus()
  await choice.press('Space')
  await expect(choice).toBeChecked()
  await expect(page.getByRole('alert')).toContainText('核对最新列表')
  expect(writes).toBe(1)
  await page.getByRole('button', { name: '同步公开仓库' }).click()
  await expect(page.getByRole('alert')).toContainText('保留上次保存的仓库')
  await expect(choice).toBeChecked()
  await page.reload()
  await expect(choice).toBeChecked()
  await choice.click()
  await page.getByRole('button', { name: '重试' }).waitFor()
  failRead = false
  await page.getByRole('button', { name: '重试' }).click()
  await expect(choice).not.toBeChecked()
  expect(writes).toBe(2)
  expect(syncs).toBe(2)
  await choice.click()
  await expect(page.getByLabel('管理员密码')).toBeVisible()
  await expect(choice).toHaveCount(0)
})

test('public list drives timeline, directory, search and project details independently of the heatmap', async ({ page }) => {
  let response = { json: [{ ...repo, id: 'broken' }] }
  await page.route(`**${publicPath}`, route => route.fulfill(response))
  await page.route('**/api/github/contributions', route => route.fulfill({ json: { calendar: null, days: [] } }))
  await page.goto(`${origin}/project`)
  const main = page.locator('.wk-inner-content')
  await expect(main.getByRole('alert')).toContainText('返回的数据')
  await expect(page.locator('.wk-contributions')).toHaveAttribute('data-source', 'empty')
  await expect(page.locator('[data-directory-project]')).toHaveCount(0)
  response = { json: [] }
  await main.getByRole('button', { name: '重试' }).click()
  await expect(main.getByRole('heading', { name: '暂无展示项目' })).toBeVisible()
  response = { json: [{ ...repo, id: 22, name: 'newer', description: 'graphics', created_at: '2026-06-01T00:00:00Z' }, repo] }
  await page.reload()
  await expect(page.locator('.wk-timeline-node strong')).toHaveText(['compiler', 'newer'])
  await page.locator('[data-directory-project="21"]').click()
  const detail = page.locator('[data-window="readme"]')
  await expect(detail).toContainText('这个项目还没有简介')
  await expect(detail.getByRole('link', { name: /在 GitHub 打开仓库/ })).toHaveAttribute('href', repo.html_url)
  await expect(detail).not.toContainText('2026-10-26')
  await detail.getByRole('button', { name: /关闭/ }).click()
  const search = page.getByRole('searchbox')
  await search.fill('graphics')
  await search.press('Enter')
  await expect(detail.getByRole('heading', { name: 'newer' })).toBeVisible()
  await expect(detail).toContainText('graphics')
})
