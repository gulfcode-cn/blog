import { test } from 'node:test'
import assert from 'node:assert/strict'
import { addFriend, changeFriendStatus, getAdminFriends, getPublicFriends, isFriendUrl } from '../src/lib/friends.js'

const link = { name: '纸船', url: 'https://纸船.example:443/日志/', icon_url: null }
const admin = {
  ...link, id: 12, version: 2, status: 'disabled', source: 'admin', site_key: 'paper.example/blog',
  friend_url: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-02T00:00:00Z', expires_at: null,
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
    'https://a.example:', 'https://a.example/%5C', 'https://a.example/%xx']) {
    assert.equal(isFriendUrl(url), false, url)
  }
  rows = [admin]
  assert.deepEqual(await getAdminFriends(), [admin])
  for (rows of [[link], [admin, admin], [{ ...admin, version: 0 }], [{ ...admin, friend_url: 'javascript:void(0)' }]]) {
    await assert.rejects(getAdminFriends(), { code: 'invalid_response' })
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
