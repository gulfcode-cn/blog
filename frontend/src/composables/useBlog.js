import { computed, reactive } from 'vue'
import { demoEditions, demoItems, demoRepositories } from '../data/demo.js'
import { getEditions, getItems, getPublicProjects, updateItemStatus, ApiError } from '../lib/api.js'
import { getPublicFriends } from '../lib/friends.js'
import projectSnapshot from '../data/workspace-projects.json'
import { mergeDemoDraft, validateDraft } from '../lib/import-preview.js'

export const dataMode = import.meta.env.VITE_DATA_SOURCE === 'api' ? 'api' : 'mock'
export const isDemo = dataMode === 'mock'
const copy = (value) => JSON.parse(JSON.stringify(value))
const state = reactive({
  editions: [], editionsState: 'idle', editionsError: '',
  itemLists: {}, itemStates: {}, itemErrors: {},
  repositories: isDemo ? copy(demoRepositories) : [],
  projects: isDemo ? projectSnapshot.projects : [], projectsState: isDemo ? 'ready' : 'idle', projectsError: '',
  friends: [], friendsState: isDemo ? 'ready' : 'idle', friendsError: '',
})

// 每个栏目单独计数。切回来重新读取时，旧请求即使晚到也不能覆盖新列表。
function publicListLoader(key, read) {
  let latest = 0
  const status = `${key}State`, failure = `${key}Error`
  return async function load({ background = false } = {}) {
    if (isDemo) return
    const version = ++latest
    // 从外站切回时保留现有卡片，避免长列表滚动位置和键盘焦点跳回开头。
    if (!background || state[status] !== 'ready') {
      state[status] = 'loading'
      state[key] = []
    }
    state[failure] = ''
    try {
      const rows = await read()
      if (version !== latest) return
      state[key] = rows
      state[status] = 'ready'
    } catch (error) {
      if (version !== latest) return
      state[key] = []
      state[status] = 'error'
      state[failure] = error.status === 404 ? 'request_failed' : error.code || 'network_error'
    }
  }
}
const loadProjects = publicListLoader('projects', getPublicProjects)
const loadFriends = publicListLoader('friends', getPublicFriends)

let editionsRequest
let editionsStale = false
const itemRequests = new Map()
const pause = () => new Promise((resolve) => setTimeout(resolve, 180))

async function loadEditions(force = false) {
  if (editionsRequest) return editionsStale ? editionsRequest.then(() => loadEditions()) : editionsRequest
  if (!force && !editionsStale && state.editionsState === 'ready') return
  editionsStale = false
  state.editionsState = 'loading'
  state.editionsError = ''
  editionsRequest = (async () => {
    try {
      if (isDemo) {
        await pause()
        if (!state.editions.length) state.editions = copy(demoEditions)
      } else state.editions = await getEditions()
      state.editionsState = 'ready'
    } catch (error) {
      state.editionsState = 'error'
      state.editionsError = error.code || 'network_error'
    } finally { editionsRequest = null }
  })()
  return editionsRequest
}

async function loadItems(id, force = false) {
  if (itemRequests.has(id)) return itemRequests.get(id)
  if (!force && state.itemStates[id] === 'ready') return
  state.itemStates[id] = 'loading'
  state.itemErrors[id] = ''
  const promise = (async () => {
    try {
      if (isDemo) {
        await pause()
        state.itemLists[id] ??= copy(demoItems[id] || [])
      } else state.itemLists[id] = await getItems(id)
      state.itemStates[id] = 'ready'
    } catch (error) {
      state.itemStates[id] = 'error'
      state.itemErrors[id] = error.code || 'network_error'
    } finally { itemRequests.delete(id) }
  })()
  itemRequests.set(id, promise)
  return promise
}

function courseProgress(course) {
  if (!isDemo) return course.progress
  const current = (state.itemLists[course.id] ?? demoItems[course.id] ?? []).filter(item => !item.is_outdated)
  if (!current.length) return null
  const completed = current.filter(item => item.status === 'completed').length
  const inProgress = current.filter(item => item.status === 'in_progress').length
  return {
    percentage: (completed + inProgress * 0.5) / current.length * 100,
    status: completed === current.length ? 'completed' : completed || inProgress ? 'in_progress' : 'not_started',
  }
}

function saveDemoStatuses(id, statuses) {
  if (!isDemo) return
  state.itemLists[id] = (state.itemLists[id] || []).map((item) => ({ ...item, status: statuses[item.id] || item.status }))
}

async function saveItemStatus(editionId, itemId, status) {
  if (isDemo) throw new ApiError('request_failed')
  const savedStatus = await updateItemStatus(itemId, status)
  // 收到后端成功响应后才更新共享数据，公开学习页会读到相同状态。
  state.itemLists[editionId] = (state.itemLists[editionId] || []).map(item => item.id === itemId ? { ...item, status: savedStatus } : item)
  editionsStale = true
  return savedStatus
}

function saveDemoSelection(ids) {
  if (!isDemo) return
  state.repositories.forEach((repo) => { repo.selected = ids.includes(repo.id) })
}

function importDemoDraft(raw) {
  if (!isDemo) return
  const draft = validateDraft(raw)
  let edition = state.editions.find((row) => row.source_url === draft.source_url)
  if (!edition) {
    edition = { id: Math.max(0, ...state.editions.map((row) => row.id)) + 1 }
    state.editions.push(edition)
  }
  Object.assign(edition, { course_name: draft.course_name, edition_label: draft.edition_label, source_url: draft.source_url })
  const largestId = Math.max(0, ...Object.values(state.itemLists).flat().map((item) => item.id), ...Object.values(demoItems).flat().map((item) => item.id))
  state.itemLists[edition.id] = mergeDemoDraft(draft, edition.id, state.itemLists[edition.id] || copy(demoItems[edition.id] || []), largestId + 1)
  state.itemStates[edition.id] = 'ready'
  return edition.id
}

export function useBlog() {
  return {
    state, isDemo, loadProjects, loadFriends, loadEditions, loadItems, courseProgress, saveDemoStatuses, saveItemStatus, saveDemoSelection, importDemoDraft,
    selectedRepositories: computed(() => state.repositories.filter((repo) => repo.selected)),
  }
}
