import { ApiError, requestJson } from './api.js'

const adminPath = '/api/admin/friends'
const isPositive = value => Number.isSafeInteger(value) && value > 0
const isText = value => typeof value === 'string' && value.trim().length > 0
const isDate = value => isText(value) && Number.isFinite(Date.parse(value))

// 交给浏览器打开或加载前，按浏览器自己的网址解析结果再检查一次。站点去重由 Go 负责。
export function isFriendUrl(value) {
  if (!isText(value) || !/^https:\/\/[^/:@?#]+(?::443)?(?:[/?#]|$)/i.test(value)) return false
  if (/[\s\\\p{Cc}]|%(?![\da-f]{2})|%5c/iu.test(value)) return false
  try {
    const url = new URL(value)
    const host = url.hostname.replace(/\.$/, '')
    return host.includes('.') && !host.endsWith('.localhost') && !/\.\d+$/.test(host)
  } catch {
    return false
  }
}

function isLink(row) {
  return isText(row?.name) && isFriendUrl(row.url) && !/[?#]/.test(row.url)
    && (row.icon_url === null || isFriendUrl(row.icon_url))
}

function isAdminLink(row) {
  return isLink(row) && isPositive(row.id) && isPositive(row.version) && isText(row.site_key)
    && ['admin', 'visitor'].includes(row.source) && ['pending', 'approved', 'disabled', 'rejected'].includes(row.status)
    && (row.friend_url === null || isFriendUrl(row.friend_url))
    && isDate(row.created_at) && isDate(row.updated_at)
    && (row.status === 'pending' ? isDate(row.expires_at) : row.expires_at === null)
}

export async function getPublicFriends() {
  const rows = await requestJson('/api/friends', { expectedStatus: 200 })
  // 公开端只有三个字段，不能误把管理列表当作公开卡片。
  if (!Array.isArray(rows) || !rows.every(row => isLink(row) && Object.keys(row).length === 3)
    || new Set(rows.map(row => row.url)).size !== rows.length) throw new ApiError('invalid_response')
  return rows
}

export async function getAdminFriends() {
  const rows = await requestJson(adminPath, { expectedStatus: 200 })
  if (!Array.isArray(rows) || !rows.every(isAdminLink)
    || new Set(rows.map(row => row.id)).size !== rows.length) throw new ApiError('invalid_response')
  return rows
}

export async function addFriend({ name, url, icon_url, friend_url }) {
  const body = { name, url, icon_url, friend_url }
  const result = await requestJson(adminPath, { method: 'POST', body, expectedStatus: 201 })
  if (result?.update !== true) throw new ApiError('invalid_response')
}

export async function changeFriendStatus({ id, version }, action) {
  if (!isPositive(id) || !isPositive(version) || !['disable', 'restore'].includes(action)) throw new ApiError('invalid_input')
  const row = await requestJson(adminPath + '/' + id, { method: 'PATCH', body: { action, version }, expectedStatus: 200 })
  const expected = action === 'disable' ? 'disabled' : 'approved'
  if (!isAdminLink(row) || row.id !== id || row.version !== version + 1 || row.status !== expected) {
    throw new ApiError('invalid_response')
  }
  return row
}
