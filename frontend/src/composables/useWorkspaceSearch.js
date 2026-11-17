import { computed, watch } from 'vue'
import projectSnapshot from '../data/workspace-projects.json'
import { useBlog } from './useBlog.js'
import { useLanguage } from './useLanguage.js'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'

const normalize = value => String(value || '').normalize('NFKC').toLowerCase()
const kindWords = { lecture: 'lecture lectures 课程学习', lab: 'lab labs 实验', homework: 'homework hw 作业', project: 'project projects 项目实践' }

// Search the current page's content, including checklists that are still collapsed.
// These are the existing read-only course APIs, not a new server search endpoint.
export function useWorkspaceSearch(section, query) {
  const { state, loadEditions, loadItems } = useBlog()
  const { t } = useLanguage()
  const tokens = computed(() => normalize(query.value).trim().split(/\s+/).filter(Boolean))
  const searching = computed(() => tokens.value.length > 0)
  const matches = text => tokens.value.every(token => normalize(text).includes(token))
  const projects = computed(() => projectSnapshot.projects.filter(repo => matches([
    repo.name, repo.date, ...repo.tags, repo.readme, ...repo.files.map(file => file.name),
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
      detail: repo.files.find(file => matches(file.name))?.name || repo.date,
    }))
    return [] // Blog and Friend have no published content yet.
  })
  const loading = computed(() => searching.value && section.value === 'learning' && (
    ['idle', 'loading'].includes(state.editionsState) || state.editions.some(course => !state.itemStates[course.id] || state.itemStates[course.id] === 'loading')
  ))
  const incomplete = computed(() => searching.value && section.value === 'learning' && (
    state.editionsState === 'error' || state.editions.some(course => state.itemStates[course.id] === 'error')
  ))
  watch([section, () => tokens.value.join(' '), () => state.editions.map(course => course.id).join(',')], async (_, __, onCleanup) => {
    if (section.value !== 'learning' || !searching.value) return
    let active = true
    onCleanup(() => { active = false })
    await loadEditions()
    if (!active) return
    const queue = [...state.editions]
    await Promise.all(Array.from({ length: Math.min(3, queue.length) }, async () => {
      while (active && queue.length) await loadItems(queue.shift().id)
    }))
  }, { immediate: true })
  async function retry() {
    if (state.editionsState === 'error') await loadEditions(true)
    await Promise.all(state.editions.filter(course => state.itemStates[course.id] === 'error').map(course => loadItems(course.id, true)))
  }
  return { projects, courses, results, searching, loading, incomplete, retry }
}
