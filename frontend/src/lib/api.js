import { LEARNING_KINDS } from './learning-kinds.js'
import { safeExternalUrl } from './urls.js'
import { site } from '../config/site.js'

export class ApiError extends Error {
  constructor(code, status = 0) {
    super(code)
    this.code = code
    this.status = status
  }
}

const isId = (value) => Number.isSafeInteger(value) && value > 0
const isText = (value) => typeof value === 'string' && value.trim().length > 0

// 只给页面提供等待时间，写请求由用户决定是否重试。
function retryAfterSeconds(value) {
  if (!value) return
  if (/^\d+$/.test(value)) {
    const seconds = Number(value)
    return Number.isSafeInteger(seconds) ? seconds : undefined
  }
  // Date.parse 也接受小数等非 HTTP 日期，按标准 GMT 格式回读一次。
  const time = Date.parse(value)
  if (Number.isFinite(time) && new Date(time).toUTCString() === value) {
    return Math.max(0, Math.ceil((time - Date.now()) / 1000))
  }
}

function isCourseProgress(progress) {
  // Missing means an older API, while null means there are no current items.
  if (progress == null) return true
  const { percentage, status } = progress
  if (!Number.isFinite(percentage) || percentage < 0 || percentage > 100) return false
  if (percentage === 0) return status === 'not_started'
  if (percentage === 100) return status === 'completed'
  return status === 'in_progress'
}

export function validateEditions(value) {
  if (!Array.isArray(value) || !value.every((row) => row && isId(row.id)
    && isText(row.course_name) && isText(row.edition_label) && isText(row.source_url)
    && isCourseProgress(row.progress))
    || new Set(value.map((row) => row.id)).size !== value.length) {
    throw new ApiError('invalid_response')
  }
  return [...value].sort((a, b) => a.id - b.id)
}

export function validateItems(value, editionId) {
  if (!Array.isArray(value) || !value.every((row) => row && isId(row.id)
    && row.edition_id === editionId && isText(row.title)
    && LEARNING_KINDS.includes(row.kind)
    && (row.is_outdated === undefined || typeof row.is_outdated === 'boolean')
    && ['not_started', 'in_progress', 'completed'].includes(row.status))
    || new Set(value.map((row) => row.id)).size !== value.length) {
    throw new ApiError('invalid_response')
  }
  // The server owns position/id ordering. Do not re-sort by id in the browser.
  // Older API responses omit the flag; explicit non-boolean values are invalid.
  return value.map(row => ({ ...row, is_outdated: row.is_outdated ?? false }))
}

export async function requestJson(path, { timeout = 10000, fetcher = fetch, method = 'GET', body, expectedStatus } = {}) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeout)
  try {
    const fileBody = body instanceof Blob
    const response = await fetcher(path, {
      method,
      credentials: 'same-origin',
      signal: controller.signal,
      headers: { Accept: 'application/json', ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) },
      ...(body === undefined ? {} : { body: fileBody ? body : JSON.stringify(body) }),
    })
    const type = response.headers.get('content-type') || ''
    const isJson = type.toLowerCase().includes('application/json')
    if (!response.ok) {
      const error = new ApiError(response.status === 404 ? 'not_found' : 'request_failed', response.status)
      if (response.status === 429) error.retryAfter = retryAfterSeconds(response.headers.get('retry-after'))
      const inputError = response.status === 400 || response.status === 409
      if (isJson && (inputError || response.status === 429 || response.status === 503)) {
        const detail = await response.json().catch(() => null)
        if (isText(detail?.error) && (inputError || /^[a-z][a-z0-9_]*$/.test(detail.error))) error.reason = detail.error
        if (inputError && isText(detail?.field)) error.field = detail.field
        if (fileBody && error.reason === 'invalid_course_import' && error.field && isText(detail.message)) {
          error.validation = { field: error.field, message: detail.message }
        }
      }
      throw error
    }
    if (!isJson || (expectedStatus !== undefined && response.status !== expectedStatus)) throw new ApiError('invalid_response')
    try {
      return await response.json()
    } catch (error) {
      if (controller.signal.aborted) throw error
      throw new ApiError('invalid_response')
    }
  } catch (error) {
    if (error instanceof ApiError) throw error
    throw new ApiError(controller.signal.aborted ? 'timeout' : 'network_error')
  } finally {
    clearTimeout(timer)
  }
}

export const getEditions = async () => validateEditions(await requestJson('/api/course-editions'))
export const getItems = async (id) => validateItems(await requestJson(`/api/course-editions/${id}/items`), id)

export async function importCourseFile(file) {
  // Preserve the document bytes so Go can reject duplicate fields and malformed UTF-8.
  const result = await requestJson('/api/course-imports', { method: 'POST', body: file, timeout: 30000 })
  if (!['created', 'updated', 'unchanged'].includes(result?.import)) throw new ApiError('invalid_response')
  return result.import
}

const repositoryPath = `/api/github/repositories/${encodeURIComponent(site.githubUsername)}`

export function validateRepositories(rows, admin = false) {
  const nullableText = value => value === null || typeof value === 'string'
  if (!Array.isArray(rows) || !rows.every(row => row && isId(row.id) && isText(row.name)
    && safeExternalUrl(row.html_url) && isText(row.created_at) && Number.isFinite(Date.parse(row.created_at))
    && nullableText(row.description) && nullableText(row.language)
    && (!admin || typeof row.selected === 'boolean'))
    || new Set(rows.map(row => row.id)).size !== rows.length) throw new ApiError('invalid_response')
  return rows
}

export async function getPublicProjects() {
  const rows = validateRepositories(await requestJson(repositoryPath))
  return rows.sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at) || a.id - b.id)
    .map(row => ({
      id: row.id, name: row.name, description: row.description, url: row.html_url,
      date: new Date(row.created_at).toISOString().slice(0, 10), tags: row.language ? [row.language] : [],
    }))
}

export async function getAdminRepositories() {
  const rows = validateRepositories(await requestJson('/api/admin/github/repositories'), true)
  return rows.sort((a, b) => a.name.localeCompare(b.name) || a.id - b.id)
}

export async function syncRepositories() {
  const result = await requestJson(`${repositoryPath}/sync`, { method: 'POST', timeout: 60000 })
  if (result?.synced !== true) throw new ApiError('invalid_response')
}

export async function toggleRepository(id) {
  if (!isId(id)) throw new ApiError('invalid_response')
  const result = await requestJson(`/api/github/repositories/select/${id}`, { method: 'PATCH' })
  if (result?.selected_status_changed !== true) throw new ApiError('invalid_response')
}

export async function updateItemStatus(id, status) {
  if (!isId(id) || !['not_started', 'in_progress', 'completed'].includes(status)) throw new ApiError('invalid_status')
  const result = await requestJson(`/api/learning-items/${id}/status`, { method: 'PATCH', body: { status } })
  if (!result || result.status !== status) throw new ApiError('invalid_response')
  return result.status
}

export function validateSession(value) {
  if (!value || typeof value.authenticated !== 'boolean') throw new ApiError('invalid_response')
  return value.authenticated
}

export const getAdminSession = async () => validateSession(await requestJson('/api/admin/session'))
export async function loginAdmin(password) {
  const authenticated = validateSession(await requestJson('/api/admin/login', { method: 'POST', body: { password } }))
  if (!authenticated) throw new ApiError('invalid_response')
}
export async function logoutAdmin() {
  const authenticated = validateSession(await requestJson('/api/admin/logout', { method: 'POST' }))
  if (authenticated) throw new ApiError('invalid_response')
}
