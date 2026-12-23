import { test, expect } from '@playwright/test'

const origin = 'http://127.0.0.1:' + (process.env.PLAYWRIGHT_API_PORT || '5174')
const paper = { name: '纸船日志', url: 'https://Paper.example:443/博客/', icon_url: 'https://cdn.example/missing.png' }
const lab = { name: 'Tiny Lab', url: 'https://lab.example/', icon_url: null }

test('one public read feeds the cards, directory, count and search, including safe icon fallback', async ({ page }) => {
  let reads = 0, rows = [paper, lab, { ...lab, name: '<img src=x>', url: 'https://html.example' }]
  await page.route('**/api/friends', route => {
    expect(route.request().method()).toBe('GET')
    reads++
    return route.fulfill({ json: rows })
  })
  await page.route(paper.icon_url, route => {
    expect(route.request().headers().referer).toBeUndefined()
    return route.abort()
  })
  const icon = 'https://cdn.example/avatar.png'
  await page.route(icon, route => route.fulfill({ path: 'public/avatar.png' }))
  await page.goto(origin + '/friend')
  const cards = page.locator('.wk-friend-card')
  const count = page.locator('.wk-count')
  const tree = page.locator('.wk-tree')
  await expect(count).toHaveText('3 个站点')
  await expect(cards.locator('bdi')).toHaveText(rows.map(row => row.name))
  await expect(tree.getByRole('button')).toHaveText(rows.map(row => row.name))
  await expect(cards.locator('img')).toHaveCount(0)
  await expect(cards.first().locator('.wk-friend-icon')).toHaveText('纸')
  await expect(cards.first()).toHaveAttribute('href', paper.url)
  await expect(cards.first()).toHaveAttribute('rel', 'noopener noreferrer')
  await expect(cards.first()).toHaveAttribute('target', '_blank')
  await tree.getByRole('button', { name: lab.name }).click()
  await expect(cards.nth(1)).toBeFocused()
  const search = page.getByRole('searchbox')
  await search.fill('纸船 PAPER.example')
  await expect(cards).toHaveCount(1)
  await expect(count).toHaveText('1 个站点')
  await expect(page.locator('[data-result-type="friend"]')).toContainText(paper.url)
  await search.press('Enter')
  await expect(cards.first()).toBeFocused()
  expect(reads).toBe(1)
  await page.locator('.wk-section-nav [data-section="blog"]').click()
  rows = [{ ...lab, icon_url: icon }]
  await page.locator('.wk-section-nav [data-section="friend"]').click()
  await expect(page.locator('.wk-friend-content')).toContainText('没有匹配')
  await expect(cards).toHaveCount(0)
  await expect(page.locator('.wk-search-results')).not.toContainText(paper.name)
  await search.clear()
  await expect(tree.getByRole('button')).toHaveText([lab.name])
  await expect(cards).toHaveCount(1)
  await expect(cards.locator('img')).toHaveAttribute('referrerpolicy', 'no-referrer')
  await expect.poll(() => cards.locator('img').evaluate(image => image.naturalWidth)).toBeGreaterThan(0)
  await page.locator('.wk-language').click()
  await expect(count).toHaveText('1 site')
  await page.getByRole('button', { name: 'Open Mail' }).click()
  await expect(page.getByRole('dialog', { name: 'contact' })).toBeVisible()
  expect(reads).toBe(2)
})

test('waiting, failure, an invalid response, a search miss and an empty public list are distinct', async ({ page }) => {
  let release
  const waiting = new Promise(resolve => { release = resolve })
  let response = { status: 500, json: { error: 'internal_error' } }
  await page.route('**/api/friends', async route => {
    await waiting
    await route.fulfill(response)
  })
  await page.goto(origin + '/friend')
  const main = page.locator('.wk-friend-content')
  await expect(main.locator('.spinner')).toBeVisible()
  await expect(main.locator('.wk-count')).toHaveCount(0)
  await page.getByRole('searchbox').fill('test')
  release()
  await expect(main.getByRole('alert')).toContainText('暂时无法读取')
  await expect(main).not.toContainText('暂无友链')
  const results = page.locator('.wk-search-results')
  await expect(results.getByRole('alert')).toContainText('结果不完整')
  await expect(results).not.toContainText('0 条结果')
  response = { json: [{ ...lab, status: 'disabled' }] }
  await results.getByRole('button', { name: '重试' }).click()
  await expect(main.getByRole('alert')).toContainText('返回的数据')
  response = { json: [] }
  await main.getByRole('button', { name: '重试' }).click()
  await expect(main).toContainText('没有匹配')
  await page.getByRole('searchbox').clear()
  await expect(main).toContainText('暂无友链')
  await expect(main.locator('.wk-count')).toHaveText('0 个站点')
  await expect(page.getByTestId('island-stage')).toBeVisible()
})

test('phone directory focuses long names, a background refresh keeps focus and removes hidden cards', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 700 })
  let rows = Array.from({ length: 15 }, (_, i) => ({ ...lab, name: 'X'.repeat(27) + i, url: lab.url + 'a'.repeat(100) + i }))
  await page.route('**/api/friends', route => route.fulfill({ json: rows }))
  await page.goto(origin + '/friend')
  await page.locator('.wk-drawer-toggle').click()
  await page.locator('.wk-tree button').last().click()
  const last = page.locator('.wk-friend-card').last()
  await expect(last).toBeFocused()
  await expect(last).toBeInViewport()
  await expect(page.locator('.wk-drawer-toggle')).toHaveAttribute('aria-expanded', 'false')
  const refresh = async () => {
    const read = page.waitForResponse('**/api/friends')
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
    await (await read).finished()
  }
  await refresh()
  await expect(last).toBeFocused()
  await expect(last).toBeInViewport()
  expect(await page.locator('.wk-content-surface').evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
  rows = []
  await refresh()
  await expect(page.locator('.wk-count')).toHaveText('0 个站点')
  await expect(page.locator('.wk-friend-card, .wk-tree button')).toHaveCount(0)
})

const application = '**/api/friend-applications'
const requestData = { name: '纸船', url: 'https://paper.example/blog', friend_url: 'https://paper.example/links', icon_url: '' }

async function openApplication(page) {
  await page.goto(origin + '/friend')
  await page.getByRole('button', { name: '申请友链', exact: true }).click()
  const dialog = page.getByRole('dialog', { name: '申请友链' })
  await dialog.getByLabel('网站昵称').fill('  纸船  ')
  await dialog.getByLabel('博客主页').fill(requestData.url)
  return dialog
}

test('visitor copies the site details, supplies a backlink and receives one private receipt', async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: async text => { window.copiedSite = text } } })
  })
  await page.route('**/api/friends', route => route.fulfill({ json: [] }))
  let release
  const waiting = new Promise(resolve => { release = resolve })
  const posts = []
  await page.route(application, async route => {
    posts.push([route.request().method(), route.request().postDataJSON()])
    await waiting
    await route.fulfill({ status: 202, json: { result: 'received' } })
  })
  const dialog = await openApplication(page)
  await dialog.getByRole('button', { name: '复制本站信息' }).click()
  expect(await page.evaluate(() => window.copiedSite)).toBe('代码海湾\nhttps://gulfcode.cn/\nhttps://gulfcode.cn/avatar.png')
  const submit = dialog.locator('[type="submit"]')
  await expect(submit).toBeDisabled()
  await dialog.getByLabel('友链页').fill(requestData.friend_url)
  await dialog.getByLabel('网站昵称').fill('⛵'.repeat(31))
  await expect(submit).toBeDisabled()
  await dialog.getByLabel('网站昵称').fill(' 纸船 ')
  await dialog.getByLabel('图标地址').fill('http://invalid.example/icon')
  await expect(dialog).toContainText('HTTPS')
  await expect(submit).toBeDisabled()
  await dialog.getByLabel('图标地址').clear()
  await submit.click()
  await expect(submit).toBeDisabled()
  await dialog.locator('form').evaluate(form => form.requestSubmit())
  await dialog.getByRole('button', { name: '关闭 申请友链' }).click()
  await page.locator('[data-dock="apply"]').click()
  await expect(submit).toBeDisabled()
  release()
  await expect(dialog.getByRole('status')).toContainText('申请已收到')
  await dialog.getByRole('button', { name: '完成' }).click()
  await expect(page.getByText('暂无友链')).toBeVisible()
  await expect(page.locator('.wk-friend-card, .wk-tree button')).toHaveCount(0)
  expect(posts).toEqual([['POST', requestData]])
})

test('unconfirmed and rate-limited applications keep the draft and offer Mail without a second automatic POST', async ({ page }) => {
  await page.route('**/api/friends', route => route.fulfill({ json: [lab] }))
  let posts = 0, response
  await page.route(application, route => { posts++; return route.fulfill(response) })
  const dialog = await openApplication(page)
  await dialog.getByLabel('友链页').fill(requestData.friend_url)
  const responses = [
    [400, { error: 'invalid_input', field: 'friend_url' }, '请检查友链页'],
    [429, { error: 'ip_pending' }, '本网络已有待审申请'],
    [429, { error: 'rate_limited' }, '12 秒'],
    [503, { error: 'applications_unavailable' }, '服务繁忙、待审名额已满或申请暂停'],
    [202, { result: 'approved' }, '无法确认'],
  ]
  for (const [status, json, text] of responses) {
    response = { status, json, headers: { 'Retry-After': '12' } }
    await dialog.getByRole('button', { name: '提交申请' }).click()
    await expect(dialog.getByRole('alert')).toContainText(text)
    await expect(dialog.getByLabel('友链页')).toHaveValue(requestData.friend_url)
    if (status === 400) await expect(dialog.getByLabel('友链页')).toHaveAttribute('aria-invalid', 'true')
  }
  await dialog.getByRole('button', { name: '通过 Mail 联系我' }).click()
  await expect(page.getByRole('dialog', { name: 'contact' })).toBeVisible()
  await expect(page.locator('.wk-friend-card')).toHaveCount(1)
  expect(posts).toBe(responses.length)
})

test('the phone application works in English, including manual copy and minimize', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 700 })
  await page.addInitScript(() => { Object.defineProperty(navigator, 'clipboard', { value: undefined }) })
  await page.route('**/api/friends', route => route.fulfill({ json: [lab] }))
  const dialog = await openApplication(page)
  await dialog.getByRole('button', { name: '复制本站信息' }).click()
  await expect(dialog).toContainText('手动复制')
  await dialog.getByLabel('网站昵称').press('Escape')
  await expect(dialog).toBeHidden()
  await expect(page).toHaveURL(origin + '/friend')
  await page.locator('.wk-language').click()
  await page.getByRole('button', { name: 'Apply for a link', exact: true }).click()
  const restored = page.getByRole('dialog', { name: 'Apply for a link' })
  await expect(restored.getByLabel('Blog homepage')).toHaveValue(requestData.url)
  await expect(restored.getByRole('button', { name: 'Submit request' })).toBeInViewport()
  expect(await restored.locator('.wk-window-body').evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
  expect(await page.locator('.wk-content-surface').evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
})

test('the sample page keeps Mail without sending applications', async ({ page }) => {
  await page.goto('/friend')
  await expect(page.getByTestId('island-stage')).toBeVisible()
  await expect(page.getByRole('button', { name: '打开 Mail' })).toBeVisible()
  await expect(page.getByRole('button', { name: '申请友链' })).toHaveCount(0)
})
