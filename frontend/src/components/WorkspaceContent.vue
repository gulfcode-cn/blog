<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import WorkspaceContributions from './WorkspaceContributions.vue'
import ProjectTimeline from './ProjectTimeline.vue'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import CourseCard from './CourseCard.vue'
import ContentState from './ContentState.vue'

const props = defineProps({ section: String, query: String, projects: Array, courses: Array, searchLoading: Boolean, searchIncomplete: Boolean })
const contributions = ref(null)
const timeline = ref(null), cards = new Map()
async function chooseCourse(id, kind, itemId, focus) { await nextTick(); await cards.get(id)?.reveal(kind, itemId, focus) }
defineExpose({ chooseCourse, chooseProject: id => timeline.value?.focusProject(id) })
const emit = defineEmits(['readme'])
const { state, isDemo, loadEditions, loadProjects } = useBlog()
const { t, locale } = useLanguage()
const route = useRoute()
const detail = computed(() => state.editions.find(course => String(course.id) === route.query.course))
function openProject(repo, event) {
  if (route.params.section === 'project') emit('readme', repo, event)
}
watch(() => props.section, section => { if (section === 'learning') loadEditions() }, { immediate: true })
</script>
<template>
  <div class="wk-inner-content" :class="{ 'wk-project-content': section === 'project' }">
    <div class="wk-page-heading">
      <div><span class="wk-page-path">~/{{ section }}</span><h2>{{ section }}</h2></div>
      <span v-if="section === 'project'" class="wk-project-motif" aria-hidden="true"><i></i><i></i></span>
      <span v-if="isDemo && section === 'learning'" class="wk-sample">{{ t('demoShort') }}</span>
    </div>
    <div v-if="section === 'project'" class="wk-project-scene">
      <ContentState v-if="state.projectsState !== 'ready'" :state="state.projectsState === 'idle' ? 'loading' : state.projectsState" :error="state.projectsError" @retry="loadProjects" />
      <ProjectTimeline v-else-if="projects.length" ref="timeline" :projects="projects" @ripple="contributions?.ripple($event)" @readme="openProject" />
      <ContentState v-else :title="query ? t('searchEmpty') : t('noProjects')" :note="query ? t('searchEmptyHint') : t('noProjectsNote')" icon="folder" />
      <WorkspaceContributions ref="contributions" />
      <p v-if="projects.length" class="wk-project-hint">{{ locale === 'zh' ? '拖动水面 · 滚轮缩放 · 方向键选择 · Enter 打开' : 'Drag to pan · Scroll to zoom · Arrows to select · Enter to open' }}</p>
    </div>
    <template v-else-if="section === 'learning'">
      <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState === 'idle' ? 'loading' : state.editionsState" :error="state.editionsError" @retry="loadEditions(true)" />
      <div v-else-if="route.query.course" class="wk-course-detail"><RouterLink class="wk-action" to="/learning">← {{ t('learning') }}</RouterLink><ContentState :title="detail ? `${detail.course_name} · ${t('contentSoon')}` : t('pageMissing')" :note="locale === 'zh' ? '返回学习页可查看课程清单。' : 'Return to learning to see the course checklist.'" /></div>
      <div v-else-if="courses.length" class="wk-learning-list"><CourseCard v-for="(course, index) in courses" :key="course.id" :ref="el => el ? cards.set(course.id, el) : cards.delete(course.id)" :course="course" :index="index" :detail-to="`/learning?course=${course.id}`" /></div>
      <ContentState v-else-if="searchLoading" state="loading" />
      <ContentState v-else-if="searchIncomplete" :title="t('loadError')" />
      <ContentState v-else :title="query ? t('searchEmpty') : t('noCourses')" :note="query ? t('searchEmptyHint') : t('noCoursesNote')" />
    </template>
    <ContentState v-else-if="section === 'blog'" :title="locale === 'zh' ? '还没有公开文章' : 'No published posts yet'" :note="query ? t('searchEmpty') : ''" icon="file" />
    <ContentState v-else :title="locale === 'zh' ? '友情站待添加' : 'Friends will appear here'" :note="query ? t('searchEmpty') : ''" icon="external" />
  </div>
</template>
