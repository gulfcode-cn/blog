<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import WorkspaceContributions from './WorkspaceContributions.vue'
import ProjectTimeline from './ProjectTimeline.vue'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import CourseCard from './CourseCard.vue'
import ContentState from './ContentState.vue'
import AppIcon from './AppIcon.vue'
import WorkspaceJournal from './WorkspaceJournal.vue'
import WorkspaceIslands from './WorkspaceIslands.vue'
import WorkspaceFriends from './WorkspaceFriends.vue'

const props = defineProps({ section: String, query: String, projects: Array, courses: Array, friends: Array, searchLoading: Boolean, searchIncomplete: Boolean })
const contributions = ref(null)
const friendList = ref(null)
const timeline = ref(null), cards = new Map()
async function chooseCourse(id, kind, itemId, focus) { await nextTick(); await cards.get(id)?.reveal(kind, itemId, focus) }
defineExpose({
  chooseCourse,
  chooseProject: id => timeline.value?.focusProject(id),
  chooseFriend: url => friendList.value?.focusFriend(url),
})
const emit = defineEmits(['readme', 'mail', 'apply', 'friend-highlight'])
const { state, isDemo, loadEditions, loadProjects, loadFriends } = useBlog()
const { t, locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const emptyFriends = computed(() => state.friendsState === 'ready' && !state.friends.length && !props.query.trim())
const inventory = computed(() => {
  if (props.section === 'blog') return ui('0 篇文章', '0 posts')
  if (props.section === 'friend' && state.friendsState === 'ready') {
    const n = props.friends.length
    return (isDemo ? ui('样例 · ', 'Demo · ') : '') + ui(`${n} 个站点`, `${n} ${n === 1 ? 'site' : 'sites'}`)
  }
  if (props.section === 'project' && state.projectsState === 'ready') {
    const n = props.projects.length
    return ui(`${n} 个仓库`, `${n} ${n === 1 ? 'repository' : 'repositories'}`)
  }
  if (props.section === 'learning' && state.editionsState === 'ready' && !props.searchLoading && !props.searchIncomplete) {
    const n = props.courses.length
    return ui(`${n} 门课程`, `${n} ${n === 1 ? 'course' : 'courses'}`)
  }
  return ''
})
const route = useRoute()
const detail = computed(() => state.editions.find(course => String(course.id) === route.query.course))
function openProject(repo, event) {
  if (route.params.section === 'project') emit('readme', repo, event)
}
watch(() => props.section, section => { if (section === 'learning') loadEditions() }, { immediate: true })
</script>
<template>
  <div class="wk-inner-content" :class="`wk-${section}-content`">
    <div class="wk-page-heading">
      <div><span class="wk-page-path">~/{{ section }}</span><h2>{{ section }}</h2></div>
      <div v-if="section === 'friend' && (!isDemo || !emptyFriends)" class="wk-friend-actions">
        <div class="wk-friend-buttons">
          <button v-if="!emptyFriends" class="wk-inline-link" aria-haspopup="dialog" @click="emit('mail', $event)">
            <AppIcon name="mail" :size="16" />{{ ui('打开 Mail', 'Open Mail') }}
          </button>
          <button v-if="!isDemo" class="wk-action" aria-haspopup="dialog" @click="emit('apply', $event)">
            <AppIcon name="friends" :size="17" />{{ ui('申请友链', 'Apply for a link') }}
          </button>
        </div>
        <span v-if="inventory" class="wk-count">{{ inventory }}</span>
      </div>
      <span v-else-if="inventory" class="wk-count">{{ inventory }}</span>
    </div>
    <div v-if="section === 'project'" class="wk-project-scene">
      <ContentState v-if="state.projectsState !== 'ready'" :state="state.projectsState === 'idle' ? 'loading' : state.projectsState" :error="state.projectsError" @retry="loadProjects" />
      <ProjectTimeline v-else-if="projects.length" ref="timeline" :projects="projects" @ripple="contributions?.ripple($event)" @readme="openProject" />
      <ContentState v-else :title="query ? t('searchEmpty') : t('noProjects')" :note="query ? t('searchEmptyHint') : t('noProjectsNote')" icon="folder" />
      <WorkspaceContributions ref="contributions" />
    </div>
    <template v-else-if="section === 'learning'">
      <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState === 'idle' ? 'loading' : state.editionsState" :error="state.editionsError" @retry="loadEditions(true)" />
      <div v-else-if="route.query.course" class="wk-course-detail"><RouterLink class="wk-action" to="/learning">← {{ t('learning') }}</RouterLink><ContentState :title="detail ? `${detail.course_name} · ${t('contentSoon')}` : t('pageMissing')" :note="locale === 'zh' ? '返回学习页可查看课程清单。' : 'Return to learning to see the course checklist.'" /></div>
      <div v-else-if="courses.length" class="wk-learning-list"><CourseCard v-for="course in courses" :key="course.id" :ref="el => el ? cards.set(course.id, el) : cards.delete(course.id)" :course="course" :detail-to="`/learning?course=${course.id}`" /></div>
      <ContentState v-else-if="searchLoading" state="loading" />
      <ContentState v-else-if="searchIncomplete" :title="t('loadError')" />
      <ContentState v-else :title="query ? t('searchEmpty') : t('noCourses')" :note="query ? t('searchEmptyHint') : t('noCoursesNote')" />
    </template>
    <template v-else-if="section === 'friend' && !emptyFriends">
      <ContentState v-if="state.friendsState !== 'ready'" :state="state.friendsState === 'idle' ? 'loading' : state.friendsState"
        :error="state.friendsError" @retry="loadFriends" />
      <WorkspaceFriends v-else-if="friends.length" ref="friendList" :links="friends" @highlight="emit('friend-highlight', $event)" />
      <ContentState v-else icon="friends" :title="t('searchEmpty')" :note="ui('试试站点昵称或主页地址。', 'Try a site name or homepage URL.')" />
    </template>
    <section v-else-if="section === 'blog' || section === 'friend'" class="wk-empty-feature">
      <div class="wk-empty-plate">
        <WorkspaceJournal v-if="section === 'blog'" />
        <WorkspaceIslands v-else />
      </div>
      <div v-if="section === 'blog'" class="wk-empty-copy">
        <h3>{{ ui('暂无已发布文章', 'No published posts yet.') }}</h3>
        <p>{{ ui('可以先看看这个工作台背后的项目。', 'In the meantime, explore the code behind this workspace.') }}</p>
        <RouterLink class="wk-inline-link" to="/project">{{ ui('浏览项目', 'Explore projects') }} <AppIcon name="arrow" :size="16" /></RouterLink>
      </div>
      <div v-else class="wk-empty-copy">
        <h3>{{ ui('暂无友链', 'No friend links yet.') }}</h3>
        <p>{{ ui('欢迎通过邮箱联系我。', 'You can reach me directly by email.') }}</p>
        <button class="wk-inline-link" aria-haspopup="dialog" @click="emit('mail', $event)">{{ ui('打开 Mail', 'Open Mail') }} <AppIcon name="arrow" :size="16" /></button>
      </div>
    </section>
  </div>
</template>
