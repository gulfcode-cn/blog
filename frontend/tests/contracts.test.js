import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { ApiError, requestJson, validateEditions, validateItems, validateRepositories, validateSession, updateItemStatus } from '../src/lib/api.js'
import { parseDraft, validateDraft, previewDifference, mergeDemoDraft } from '../src/lib/import-preview.js'
import { demoItems } from '../src/data/demo.js'
import { safeExternalUrl } from '../src/lib/urls.js'

const example = JSON.parse(await readFile(new URL('../public/examples/course-plan.json', import.meta.url), 'utf8'))

test('repository lists require usable metadata and explicit admin checkboxes', () => {
  const repo = { id: 7, name: 'blog', created_at: '2026-03-07T13:30:00+08:00', html_url: 'https://github.com/gulfcode-cn/blog', description: null, language: null }
  assert.deepEqual(validateRepositories([]), [])
  assert.deepEqual(validateRepositories([repo]), [repo])
  assert.throws(() => validateRepositories([repo], true), ApiError)
  for (const selected of [true, false]) {
    assert.equal(validateRepositories([{ ...repo, selected }], true)[0].selected, selected)
  }
  for (const rows of [null, [repo, repo], [{ ...repo, created_at: 'unknown' }], [{ ...repo, html_url: 'javascript:alert(1)' }]]) {
    assert.throws(() => validateRepositories(rows), ApiError)
  }
  assert.throws(() => validateRepositories([{ ...repo, selected: 0 }], true), ApiError)
})

test('API accepts empty arrays, rejects null, duplicate IDs and items from another edition', () => {
  assert.deepEqual(validateEditions([]), [])
  assert.deepEqual(validateItems([], 1), [])
  assert.throws(() => validateEditions(null), ApiError)
  const course = { id: 1, course_name: 'CS168', edition_label: 'Spring 2025', source_url: 'https://sp25.cs168.io/' }
  assert.throws(() => validateEditions([course, course]), ApiError)
  assert.deepEqual(validateEditions([course]), [course])
  assert.equal(validateEditions([{ ...course, progress: null }])[0].progress, null)
  assert.equal(validateEditions([{ ...course, progress: { percentage: 0, status: 'not_started' } }])[0].progress.percentage, 0)
  assert.throws(() => validateEditions([{ ...course, progress: { percentage: 100, status: 'in_progress' } }]), ApiError)
  assert.throws(() => validateEditions([{ ...course, progress: { percentage: '60', status: 'completed' } }]), ApiError)
  assert.throws(() => validateItems([{ ...demoItems[1][0], edition_id: 2 }], 1), ApiError)
  assert.throws(() => validateItems([{ ...demoItems[1][0], status: 'unknown' }], 1), ApiError)
  assert.deepEqual(validateItems([demoItems[1][2], demoItems[1][0]], 1).map((item) => item.id), [3, 1])
})

test('HTTP errors, non-JSON responses and aborted requests surface without mock fallbacks', async () => {
  await assert.rejects(requestJson('/test', { fetcher: async () => new Response('{}', { status: 500 }) }), { code: 'request_failed', status: 500 })
  await assert.rejects(requestJson('/test', { fetcher: async () => new Response('{}', { status: 404 }) }), { code: 'not_found', status: 404 })
  await assert.rejects(requestJson('/test', { fetcher: async () => new Response('<html>fallback</html>', { headers: { 'Content-Type': 'text/html' } }) }), { code: 'invalid_response' })
  await assert.rejects(requestJson('/test', { timeout: 5, fetcher: (_, { signal }) => new Promise((_, reject) => signal.addEventListener('abort', () => reject(new Error('abort')))) }), { code: 'timeout' })
  assert.deepEqual(await requestJson('/test', { fetcher: async () => new Response('[]', { headers: { 'Content-Type': 'application/json' } }) }), [])
})

test('lab is accepted by API and import preview, remains a lab on reimport and keeps its progress', () => {
  const lab = { key: 'lab-1', kind: 'lab', title: 'Example lab', source_url: 'https://example.org/lab/1', group_key: '' }
  const draft = validateDraft({ ...example, groups: [], items: [lab] })
  const [item] = mergeDemoDraft(draft, 1)
  assert.equal(item.kind, 'lab')
  assert.equal(item.status, 'not_started')
  assert.deepEqual(validateItems([item], 1), [item])
  const [updated] = mergeDemoDraft(draft, 1, [{ ...item, status: 'completed' }])
  assert.equal(updated.kind, 'lab')
  assert.equal(updated.status, 'completed')
  assert.equal(updated.id, item.id)
  for (const kind of ['Lab', 'labs', 'unknown']) {
    assert.throws(() => validateItems([{ ...item, kind }], 1), ApiError)
    assert.throws(() => validateDraft({ ...example, items: [{ ...lab, kind }] }), { code: 'draft_row' })
  }
})

test('auth responses require a boolean and JSON writes use same-origin cookies', async () => {
  assert.equal(validateSession({ authenticated: true }), true)
  assert.equal(validateSession({ authenticated: false }), false)
  for (const value of [null, {}, { authenticated: 'false' }, { authenticated: 1 }]) {
    assert.throws(() => validateSession(value), { code: 'invalid_response' })
  }
  // 前后空格属于密码内容，传输时不得擅自 trim。
  const password = ' sample password '
  await requestJson('/api/admin/login', {
    method: 'POST', body: { password },
    fetcher: async (path, options) => {
      assert.equal(path, '/api/admin/login')
      assert.equal(options.method, 'POST')
      assert.equal(options.credentials, 'same-origin')
      assert.equal(options.headers['Content-Type'], 'application/json')
      assert.deepEqual(JSON.parse(options.body), { password })
      return new Response('{"authenticated":true}', { headers: { 'Content-Type': 'application/json' } })
    },
  })
})

test('status writes send only status and reject mismatched server acknowledgements', async () => {
  const originalFetch = globalThis.fetch
  let responseStatus = 'completed'
  globalThis.fetch = async (path, options) => {
    assert.equal(path, '/api/learning-items/7/status')
    assert.equal(options.method, 'PATCH')
    assert.equal(options.credentials, 'same-origin')
    assert.deepEqual(JSON.parse(options.body), { status: 'completed' })
    return new Response(JSON.stringify({ status: responseStatus }), { headers: { 'Content-Type': 'application/json' } })
  }
  try {
    assert.equal(await updateItemStatus(7, 'completed'), 'completed')
    responseStatus = 'in_progress'
    await assert.rejects(updateItemStatus(7, 'completed'), { code: 'invalid_response' })
    await assert.rejects(updateItemStatus(0, 'completed'), { code: 'invalid_status' })
    await assert.rejects(updateItemStatus(7, 'unknown'), { code: 'invalid_status' })
  } finally { globalThis.fetch = originalFetch }
})

test('preview rejects malformed files, duplicate keys, unsafe URLs and dangling groups', () => {
  assert.throws(() => parseDraft('{'), { code: 'draft_json' })
  assert.throws(() => validateDraft({ ...example, source_url: 'javascript:alert(1)' }), { code: 'draft_url' })
  assert.throws(() => validateDraft({ ...example, items: [example.items[0], example.items[0]] }), { code: 'draft_row' })
  assert.throws(() => validateDraft({ ...example, items: [{ ...example.items[0], group_key: 'missing' }] }), { code: 'draft_row' })
  assert.throws(() => validateDraft({ ...example, items: [{ ...example.items[0], source_url: 'data:text/html,hi' }] }), { code: 'draft_row' })
  assert.throws(() => validateDraft({ ...example, items: [] }), { code: 'draft_items' })
  assert.equal(safeExternalUrl('https://user:password@example.com'), null)
})

test('first import starts every item at not_started and does not score project groups as items', () => {
  const draft = validateDraft({ ...example, items: example.items.map((item) => ({ ...item, status: 'completed' })) })
  const result = mergeDemoDraft(draft, 12, [], 100)
  assert.equal(result.length, example.items.length)
  assert.ok(result.every((item) => item.status === 'not_started' && item.edition_id === 12))
  assert.equal(result.find((item) => item._draft_key === 'project-1a')._group, 'Project 1')
  assert.equal(result[0].id, 100)
})

test('reimport updates titles but preserves statuses, stable IDs and items absent from the file', () => {
  const draft = validateDraft({ ...example, items: [
    { ...example.items[0], title: 'Reviewed introduction' },
    { key: 'new-item', title: 'New lecture', kind: 'lecture' },
  ] })
  const difference = previewDifference(draft, demoItems[1])
  assert.deepEqual(difference, { added: 1, changed: 1, preserved: 1, retained: 5 })
  const result = mergeDemoDraft(draft, 1, demoItems[1], 7)
  assert.equal(result.length, 7)
  assert.equal(result[0].status, 'completed')
  assert.equal(result[0].id, 1)
  assert.equal(result[0].title, 'Reviewed introduction')
  assert.equal(result[1].status, 'not_started')
  assert.equal(result.find((item) => item.id === 2).status, 'in_progress')
  assert.equal(new Set(result.map((item) => item.id)).size, result.length)
})

test('outdated flags accept booleans, default only omitted fields, and preserve API order', () => {
  const item = demoItems[1][0]
  assert.equal(validateItems([item], 1)[0].is_outdated, false)
  for (const value of [true, false]) assert.equal(validateItems([{ ...item, is_outdated: value }], 1)[0].is_outdated, value)
  for (const value of [null, 0, 1, 'false', {}, []]) assert.throws(() => validateItems([{ ...item, is_outdated: value }], 1), ApiError)
  assert.deepEqual(validateItems([{ ...demoItems[1][2], is_outdated: true }, item], 1).map(row => row.id), [3, 1])
})

test('mock reimport marks absent items and restores reappearing items without resetting progress', () => {
  const draft = validateDraft(example)
  const original = mergeDemoDraft(draft, 1)
  original[0].status = 'completed'
  const partial = { ...draft, items: draft.items.slice(1) }
  const missing = mergeDemoDraft(partial, 1, original)
  const retained = missing.find(item => item.id === original[0].id)
  assert.equal(retained.is_outdated, true)
  assert.equal(retained.status, 'completed')
  const restored = mergeDemoDraft(draft, 1, missing)
  assert.equal(restored[0].id, original[0].id)
  assert.equal(restored[0].status, 'completed')
  assert.equal(restored[0].is_outdated, false)
  assert.equal(previewDifference(draft, missing).changed, 1)
})
