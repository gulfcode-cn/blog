<script setup>
import OutdatedBadge from './OutdatedBadge.vue'
import { reactive } from 'vue'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { listedKinds } from '../lib/learning-kinds.js'
import AppIcon from './AppIcon.vue'
const props = defineProps({ section: String, projects: Array, courses: Array, friends: Array, activeProject: Number, activeFriend: String })
const emit = defineEmits(['project', 'course', 'friend'])
const { state, loadItems, loadFriends } = useBlog()
const { t, locale } = useLanguage()
const expanded = reactive({}), folders = reactive({})
const folderKey = (id, kind) => `${id}-${kind}`
const items = (id, kind) => (state.itemLists[id] || []).filter(item => item.kind === kind)
const groups = id => listedKinds(state.itemLists[id] || [])
function reveal(id, kind) {
  expanded[id] = true
  if (kind) folders[folderKey(id, kind)] = true
}
defineExpose({ reveal })
async function toggleCourse(course, reveal = true) {
  expanded[course.id] = !expanded[course.id]
  if (expanded[course.id]) {
    await loadItems(course.id)
    if (reveal && expanded[course.id] && props.section === 'learning') emit('course', course.id, undefined, undefined, false)
  }
}
function toggleFolder(id, kind, reveal = true) {
  const key = folderKey(id, kind)
  folders[key] = !folders[key]
  if (folders[key] && reveal) emit('course', id, kind, undefined, false)
}
function keys(event, opened, toggle, childrenId) {
  if (!['h', 'l'].includes(event.key) || event.altKey || event.ctrlKey || event.metaKey) return
  event.stopPropagation(); event.preventDefault()
  if ((event.key === 'h' && opened) || (event.key === 'l' && !opened)) toggle()
  else if (event.key === 'l') document.getElementById(childrenId)?.querySelector('button')?.focus()
  else (event.currentTarget.closest('.wk-tree-children')?.previousElementSibling || event.currentTarget.closest('aside')?.querySelector('.wk-tree-root'))?.focus()
}
function leafKeys(event) {
  if (event.key !== 'h' || event.altKey || event.ctrlKey || event.metaKey) return
  event.preventDefault(); event.stopPropagation()
  event.currentTarget.closest('.wk-tree-children')?.previousElementSibling?.focus()
}
</script>
<template>
  <nav class="wk-tree" :aria-label="locale === 'zh' ? '当前栏目目录' : 'Current section contents'">
    <template v-if="section === 'learning'">
      <div v-for="course in courses" :key="course.id" class="wk-course-directory">
        <button :aria-expanded="!!expanded[course.id]" :aria-controls="`directory-course-${course.id}`" @click="toggleCourse(course)" @keydown="keys($event, expanded[course.id], () => toggleCourse(course, false), `directory-course-${course.id}`)"><AppIcon name="chevron" :size="13" :class="{ folded: !expanded[course.id] }" /><AppIcon name="folder" :size="15" /><span>{{ course.course_name }}<small>{{ course.edition_label }}</small></span></button>
        <div v-if="expanded[course.id]" :id="`directory-course-${course.id}`" class="wk-tree-children">
          <p v-if="state.itemStates[course.id] === 'loading'" class="wk-directory-empty" role="status">{{ t('loading') }}</p>
          <div v-else-if="state.itemStates[course.id] === 'error'" class="wk-directory-empty" role="alert">{{ t('loadError') }}<button @click="loadItems(course.id, true)">{{ t('retry') }}</button></div>
          <template v-else>
            <div v-for="kind in groups(course.id)" :key="kind" class="wk-category-directory">
              <button :data-folder="kind" :aria-label="t(kind)" :aria-expanded="!!folders[folderKey(course.id, kind)]" :aria-controls="`directory-${folderKey(course.id, kind)}`" @click="toggleFolder(course.id, kind)" @keydown="keys($event, folders[folderKey(course.id, kind)], () => toggleFolder(course.id, kind, false), `directory-${folderKey(course.id, kind)}`)"><AppIcon name="chevron" :size="12" :class="{ folded: !folders[folderKey(course.id, kind)] }" /><AppIcon name="folder" :size="15" /><span>{{ t(kind) }}</span><small aria-hidden="true">{{ items(course.id, kind).length }}</small></button>
              <div v-if="folders[folderKey(course.id, kind)]" :id="`directory-${folderKey(course.id, kind)}`" class="wk-tree-children">
                <button v-for="item in items(course.id, kind)" :key="item.id" :data-learning-item="item.id" :class="{ 'is-outdated': item.is_outdated }" @click="emit('course', course.id, kind, item.id, true)" @keydown="leafKeys"><AppIcon name="file" :size="13" /><span><small v-if="item._group">{{ item._group }}</small><span class="learning-item-title">{{ item.title }}</span><OutdatedBadge v-if="item.is_outdated" /></span></button>
                <p v-if="!items(course.id, kind).length" class="wk-directory-empty">{{ t('emptyKind') }}</p>
              </div>
            </div>
          </template>
        </div>
      </div>
      <p v-if="!courses.length" class="wk-directory-empty">{{ t(state.editionsState === 'loading' ? 'loading' : 'noCourses') }}</p>
    </template>
    <template v-else-if="section === 'project'"><button v-for="repo in projects" :key="repo.id" :data-directory-project="repo.id" :aria-current="repo.id === activeProject ? 'true' : undefined" aria-haspopup="dialog" @click="emit('project', repo.id, $event)"><AppIcon name="file" :size="14" />{{ repo.name }}</button><p v-if="!projects.length" class="wk-directory-empty">{{ t(state.projectsState === 'ready' ? 'noProjects' : state.projectsState === 'error' ? 'loadError' : 'loading') }}</p></template>
    <template v-else-if="section === 'friend'">
      <button v-for="link in friends" :key="link.url" :title="link.url" :aria-current="activeFriend === link.url ? 'true' : undefined" @click="emit('friend', link.url)">
        <AppIcon name="friends" :size="15" /><bdi>{{ link.name }}</bdi>
      </button>
      <div v-if="state.friendsState === 'error'" class="wk-search-error">
        <p>{{ t('loadError') }}</p><button @click="loadFriends">{{ t('retry') }}</button>
      </div>
      <p v-else-if="state.friendsState !== 'ready'" class="wk-directory-empty">{{ t('loading') }}</p>
      <p v-else-if="!friends.length" class="wk-directory-empty">{{ locale === 'zh' ? '暂无友情站' : 'No friends yet' }}</p>
    </template>
    <p v-else class="wk-directory-empty">{{ locale === 'zh' ? '暂无文章目录' : 'No posts yet' }}</p>
  </nav>
</template>
