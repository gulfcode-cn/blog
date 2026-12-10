import { computed, reactive } from 'vue'
import { demoEditions, demoItems, demoRepositories } from '../data/demo.js'
import { getEditions, getItems, getPublicProjects, updateItemStatus, ApiError } from '../lib/api.js'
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
})
let projectReadVersion = 0
async function loadProjects() {
  if (isDemo) return
  // 切回 Project 时重新读取。较早发出的请求可能仍在途中。
  const version = ++projectReadVersion
  state.projectsState = 'loading'
  state.projects = []
  state.projectsError = ''
  try {
    const projects = await getPublicProjects()
    if (version !== projectReadVersion) return
    state.projects = projects
    state.projectsState = 'ready'
  } catch (error) {
    if (version !== projectReadVersion) return
    state.projectsState = 'error'
    state.projectsError = error.status === 404 ? 'request_failed' : error.code || 'network_error'
  }
}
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
    state, isDemo, loadProjects, loadEditions, loadItems, courseProgress, saveDemoStatuses, saveItemStatus, saveDemoSelection, importDemoDraft,
    selectedRepositories: computed(() => state.repositories.filter((repo) => repo.selected)),
  }
}
