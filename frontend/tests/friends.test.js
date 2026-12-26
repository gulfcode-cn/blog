import { test } from 'node:test'
import assert from 'node:assert/strict'
import { addFriend, changeFriendStatus, deleteFriend, getAdminFriends, getPublicFriends, isFriendUrl, submitFriendApplication } from '../src/lib/friends.js'

const link = { name: '纸船', url: 'https://纸船.example:443/日志/', icon_url: null }
const admin = {
  ...link, id: 12, version: 2, status: 'disabled', source: 'admin', site_key: 'paper.example/blog',
  friend_url: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-02T00:00:00Z', expires_at: null,
}
const pending = {
  ...admin, source: 'visitor', status: 'pending', friend_url: 'https://links.example/友链',
  expires_at: '2026-12-08T00:00:00Z',
}

test('public friend data is distinct from management data and only allows usable HTTPS links', async t => {
  let rows = [link]
  t.mock.method(globalThis, 'fetch', async () => Response.json(rows))
  assert.deepEqual(await getPublicFriends(), [link])
  for (rows of [null, [null], [link, link], [admin], [{ ...link, url: 'https://site.example/?q=1' }],
    [{ ...link, icon_url: 'data:image/png,test' }], [{ ...link, name: '' }]]) {
    await assert.rejects(getPublicFriends(), { code: 'invalid_response' })
  }
  for (const url of ['javascript:alert(1)', 'http://paper.example', 'https://paper.example:8443',
    'https://guest@paper.example/', '//paper.example', 'https://127.1', 'https://a.localhost/', 'https://a.example\\@b.example',
    'https://a.example:', 'https://a.example/%5C', 'https://a.example/%xx', 'https://a.example/?q=%0D',
    'https://a.example/%C2%80', 'https://a..example/', 'https://a_.example/', 'https://-a.example/',
    'https://' + 'a'.repeat(64) + '.example']) {
    assert.equal(isFriendUrl(url), false, url)
  }
  rows = [admin, { ...pending, id: 13 }]
  assert.deepEqual(await getAdminFriends(), rows)
  for (rows of [[link], [admin, admin], [{ ...admin, version: 0 }], [{ ...admin, friend_url: 'javascript:void(0)' }],
    [{ ...pending, source: 'admin' }], [{ ...pending, friend_url: null }], [{ ...pending, expires_at: null }]]) {
    await assert.rejects(getAdminFriends(), { code: 'invalid_response' })
  }
})

test('visitor applications send only public input and require a generic 202 receipt', async t => {
  let status = 202, response = { result: 'received' }
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(response, { status }))
  await submitFriendApplication(pending)
  const [path, request] = fetch.mock.calls[0].arguments
  assert.equal(path, '/api/friend-applications')
  assert.equal(request.method, 'POST')
  assert.deepEqual(JSON.parse(request.body), { ...link, friend_url: pending.friend_url })
  status = 200
  await assert.rejects(submitFriendApplication(pending), { code: 'invalid_response' })
  status = 202
  for (response of [null, { result: 'approved' }, { result: 'received', id: 1 }]) {
    await assert.rejects(submitFriendApplication(pending), { code: 'invalid_response' })
  }
})

test('application errors preserve the public reason and retry delay without resubmitting', async t => {
  const now = Date.UTC(2026, 11, 22)
  t.mock.method(Date, 'now', () => now)
  let response
  const fetch = t.mock.method(globalThis, 'fetch', async () => response)
  const cases = [
    [503, 'applications_unavailable'],
    [429, 'ip_pending'],
    [429, 'rate_limited', '60', 60],
    [429, 'rate_limited', new Date(now + 5000).toUTCString(), 5],
    [429, 'rate_limited', '-1'],
    [429, 'rate_limited', '1.5'],
  ]
  for (const [status, reason, header, retryAfter] of cases) {
    const headers = header ? { 'Retry-After': header } : {}
    response = Response.json({ error: reason }, { status, headers })
    await assert.rejects(submitFriendApplication(pending), error =>
      error.status === status && error.reason === reason && error.retryAfter === retryAfter)
  }
  assert.equal(fetch.mock.callCount(), cases.length)
  response = Response.json({ error: 'unexpected text', field: 'name' }, { status: 503 })
  await assert.rejects(submitFriendApplication(pending), error =>
    error.status === 503 && error.reason === undefined && error.field === undefined)
})

test('review actions must return the same record at the next version and with the requested outcome', async t => {
  let response
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(response))
  for (const [action, status] of [['approve', 'approved'], ['reject', 'rejected']]) {
    response = { ...pending, status, version: pending.version + 1, expires_at: null }
    assert.deepEqual(await changeFriendStatus(pending, action), response)
    const [path, request] = fetch.mock.calls.at(-1).arguments
    assert.equal(path, '/api/admin/friends/12')
    assert.equal(request.method, 'PATCH')
    assert.deepEqual(JSON.parse(request.body), { action, version: pending.version })
    response.status = status === 'approved' ? 'rejected' : 'approved'
    await assert.rejects(changeFriendStatus(pending, action), { code: 'invalid_response' })
  }
  await assert.rejects(changeFriendStatus(pending, 'approved'), { code: 'invalid_input' })
  assert.equal(fetch.mock.callCount(), 4)
})

test('only hidden links can be deleted and the server must return the original record', async t => {
  let response = admin
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(response))
  for (const row of [pending, { ...admin, status: 'approved' }, { ...admin, status: 'rejected' },
    { ...admin, id: 0 }, { ...admin, version: 0 }]) {
    await assert.rejects(deleteFriend(row), { code: 'invalid_input' })
  }
  await assert.rejects(changeFriendStatus(admin, 'delete'), { code: 'invalid_input' })
  assert.equal(fetch.mock.callCount(), 0)
  await deleteFriend(admin)
  const [path, request] = fetch.mock.calls[0].arguments
  assert.equal(path, '/api/admin/friends/12')
  assert.equal(request.method, 'PATCH')
  assert.deepEqual(JSON.parse(request.body), { action: 'delete', version: 2 })
  for (response of [null, { ...admin, id: 13 }, { ...admin, version: 3 }, { ...admin, status: 'approved' },
    { ...admin, url: 'https://another.example/' }, { ...admin, site_key: 'another.example' }]) {
    await assert.rejects(deleteFriend(admin), { code: 'invalid_response' })
  }
})

test('admin writes require the agreed acknowledgement and never send internal friend fields', async t => {
  let response = { update: true }, status = 201
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(response, { status }))
  await addFriend(admin)
  const [postURL, post] = fetch.mock.calls[0].arguments
  assert.equal(postURL, '/api/admin/friends')
  assert.equal(post.method, 'POST')
  assert.deepEqual(JSON.parse(post.body), { ...link, friend_url: null })
  status = 200
  await assert.rejects(addFriend(admin), { code: 'invalid_response' })
  response = { ...admin, version: 3, status: 'approved' }
  assert.deepEqual(await changeFriendStatus(admin, 'restore'), response)
  const [patchURL, patch] = fetch.mock.calls[2].arguments
  assert.equal(patchURL, '/api/admin/friends/12')
  assert.equal(patch.method, 'PATCH')
  assert.deepEqual(JSON.parse(patch.body), { action: 'restore', version: 2 })
  for (const wrong of [{ id: 1 }, { version: 2 }, { status: 'disabled' }]) {
    response = { ...admin, version: 3, status: 'approved', ...wrong }
    await assert.rejects(changeFriendStatus(admin, 'restore'), { code: 'invalid_response' })
  }
  status = 409
  response = { error: 'site_already_exists' }
  await assert.rejects(changeFriendStatus(admin, 'restore'), { status: 409, reason: 'site_already_exists' })
  status = 400
  response = { error: 'invalid_input', field: 'url' }
  await assert.rejects(addFriend(link), { status: 400, field: 'url' })
})
