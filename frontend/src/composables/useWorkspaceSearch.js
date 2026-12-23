import { computed, watch } from 'vue'
import { useBlog } from './useBlog.js'
import { useLanguage } from './useLanguage.js'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'

const normalize = value => String(value || '').normalize('NFKC').toLowerCase()
const kindWords = { lecture: 'lecture lectures 课程学习', lab: 'lab labs 实验', homework: 'homework hw 作业', project: 'project projects 项目实践' }

// Search the current page's content, including checklists that are still collapsed.
// These are the existing read-only course APIs, not a new server search endpoint.
export function useWorkspaceSearch(section, query) {
  const { state, loadEditions, loadItems, loadProjects, loadFriends } = useBlog()
  const { t } = useLanguage()
  const tokens = computed(() => normalize(query.value).trim().split(/\s+/).filter(Boolean))
  const searching = computed(() => tokens.value.length > 0)
  const matches = text => tokens.value.every(token => normalize(text).includes(token))
  const friends = computed(() => state.friends.filter(link => matches(`${link.name} ${link.url}`)))
  const projects = computed(() => state.projects.filter(repo => matches([
    repo.name, repo.date, repo.description, ...repo.tags, repo.readme, ...(repo.files || []).map(file => file.name),
  ].join(' '))))
  const learningResults = computed(() => {
    const results = []
    for (const course of state.editions) {
      const context = `${course.course_name} ${course.edition_label}`
      if (matches(context)) results.push({ key: `course-${course.id}`, type: 'course', courseId: course.id, title: course.course_name, detail: course.edition_label })
      for (const kind of LEARNING_KINDS) {
        const items = (state.itemLists[course.id] || []).filter(item => item.kind === kind)
        if (items.length && matches(`${context} ${kindWords[kind]}`)) results.push({ key: `group-${course.id}-${kind}`, type: 'group', courseId: course.id, kind, title: t(kind), detail: context })
        for (const item of items) {
          if (matches(`${context} ${kindWords[kind]} ${item._group || ''} ${item.title} ${item.status} ${t(item.status)} ${item.is_outdated ? '已过时 outdated' : ''}`)) results.push({ key: `item-${course.id}-${item.id}`, type: 'item', courseId: course.id, kind, itemId: item.id, title: item.title, isOutdated: item.is_outdated, detail: `${context} / ${t(kind)}` })
        }
      }
    }
    return results
  })
  const courses = computed(() => !searching.value ? state.editions : state.editions.filter(course => learningResults.value.some(result => result.courseId === course.id)))
  const results = computed(() => {
    if (!searching.value) return []
    if (section.value === 'learning') return learningResults.value
    if (section.value === 'project') return projects.value.map(repo => ({
      key: `project-${repo.id}`, type: 'project', projectId: repo.id, title: repo.name,
      detail: repo.files?.find(file => matches(file.name))?.name || repo.date,
    }))
    if (section.value === 'friend') return friends.value.map(link => ({
      key: link.url, type: 'friend', title: link.name, detail: link.url,
    }))
    return []
  })
  function hasSourceState(...states) {
    if (!searching.value) return false
    if (section.value === 'project') return states.includes(state.projectsState)
    if (section.value === 'friend') return states.includes(state.friendsState)
    return section.value === 'learning' && (states.includes(state.editionsState)
      || state.editions.some(course => states.includes(state.itemStates[course.id] || 'idle')))
  }
  const loading = computed(() => hasSourceState('idle', 'loading'))
  const incomplete = computed(() => hasSourceState('error'))
  // Queries filter the same cached lists. Queue retries behind current reads to keep the three-request limit.
  let reads = Promise.resolve()
  function readChecklists(retryErrors = false) {
    const needed = () => section.value === 'learning' && searching.value
    reads = reads.then(async () => {
      if (!needed()) return
      await loadEditions(retryErrors && state.editionsState === 'error')
      const queue = state.editions.filter(course => {
        const status = state.itemStates[course.id] || 'idle'
        return status === 'idle' || (retryErrors && status === 'error')
      })
      async function readNext() {
        while (needed() && queue.length) await loadItems(queue.shift().id)
      }
      await Promise.all(Array.from({ length: Math.min(3, queue.length) }, readNext))
    })
    return reads
  }
  watch([section, searching, () => state.editions.map(course => course.id).join(',')], () => {
    if (section.value === 'learning' && searching.value) readChecklists()
  }, { immediate: true })
  function retry() {
    if (section.value === 'project') return loadProjects()
    if (section.value === 'friend') return loadFriends()
    return readChecklists(true)
  }
  return { projects, friends, courses, results, searching, loading, incomplete, retry }
}
