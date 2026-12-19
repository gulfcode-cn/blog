<script setup>
import OutdatedBadge from '../components/OutdatedBadge.vue'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import AppIcon from '../components/AppIcon.vue'
import ContentState from '../components/ContentState.vue'
import StatusBadge from '../components/StatusBadge.vue'
import ImportPreview from '../components/ImportPreview.vue'
import StudioAuth from '../components/StudioAuth.vue'
import StudioProgress from '../components/StudioProgress.vue'
import StudioRepositories from '../components/StudioRepositories.vue'
import StudioCourseImport from '../components/StudioCourseImport.vue'
import StudioFriends from '../components/StudioFriends.vue'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'
const route = useRoute()
const { state, isDemo, loadEditions, loadItems, saveDemoStatuses, saveDemoSelection } = useBlog()
const { t, locale } = useLanguage()
const activeTab = computed(() => route.params.tab || 'progress')
const tabs = [
  { key: 'progress', label: 'editProgress', icon: 'book' },
  { key: 'projects', label: 'selectProjects', icon: 'grid' },
  { key: 'import', label: 'importPlan', icon: 'upload' },
  { key: 'friends', label: 'manageFriends', icon: 'friends' },
]
const editionId = ref(null)
const statuses = ref({})
const selections = ref(state.repositories.filter((repo) => repo.selected).map((repo) => repo.id))
const applied = ref(false)
const importDirty = ref(false)
const authPanel = ref(null)
const authState = ref('unknown')
const authBusy = ref(false)
const editorOpened = ref(false)
const apiDirty = ref(false)
const apiSaving = ref(false)
watch(authState, status => { if (status === 'authenticated') editorOpened.value = true })
const editingItems = computed(() => state.itemLists[editionId.value] || [])
const progressDirty = computed(() => editingItems.value.some((item) => statuses.value[item.id] !== undefined && statuses.value[item.id] !== item.status))
const projectsDirty = computed(() => state.repositories.some((repo) => selections.value.includes(repo.id) !== repo.selected))
const dirty = computed(() => progressDirty.value || projectsDirty.value || importDirty.value || apiDirty.value)

async function prepareCourse(id) {
  applied.value = false
  statuses.value = {}
  if (!id) return
  await loadItems(id)
  if (editionId.value === id) resetStatuses()
}
function resetStatuses() {
  statuses.value = Object.fromEntries(editingItems.value.map((item) => [item.id, item.status]))
  applied.value = false
}
function changeCourse(event) {
  if (progressDirty.value && !window.confirm(t('leaveConfirm'))) {
    event.target.value = editionId.value
    return
  }
  editionId.value = Number(event.target.value)
}
function applyStatuses() { saveDemoStatuses(editionId.value, statuses.value); applied.value = true }
function applySelections() { saveDemoSelection(selections.value); applied.value = true }
function resetSelections() { selections.value = state.repositories.filter((repo) => repo.selected).map((repo) => repo.id); applied.value = false }
function allowNavigation() { return !apiSaving.value && (!dirty.value || window.confirm(t('leaveConfirm'))) }
onBeforeRouteLeave(allowNavigation)
onBeforeRouteUpdate((to, from) => {
  if (!isDemo) return allowNavigation()
  if (to.params.tab !== from.params.tab && !allowNavigation()) return false
  resetStatuses()
  resetSelections()
  importDirty.value = false
})
watch(editionId, prepareCourse)
onMounted(async () => { if (isDemo) { await loadEditions(); editionId.value = state.editions[0]?.id || null } })
function beforeUnload(event) {
  if (!isDemo && (apiDirty.value || apiSaving.value)) { event.preventDefault(); event.returnValue = '' }
}
onMounted(() => window.addEventListener('beforeunload', beforeUnload))
onUnmounted(() => window.removeEventListener('beforeunload', beforeUnload))
</script>

<template>
  <div class="studio-page" :class="{ 'studio-friends-page': activeTab === 'friends' }"><RouterLink class="text-link back-link" to="/"><AppIcon name="back" :size="16" />{{ t('backHome') }}</RouterLink>
    <div class="studio-heading"><h1>{{ t('studioTitle') }}</h1><p>{{ t('studioIntro') }}</p></div>
    <div class="notice studio-notice"><AppIcon name="info" :size="19" /><p>{{ t(isDemo ? 'studioNotice' : 'apiStudioNotice') }}</p></div>
    <nav class="studio-tabs" :aria-label="t('studioTitle')"><RouterLink v-for="tab in tabs" :key="tab.key" :to="`/studio/${tab.key}`" :class="{ active: activeTab === tab.key }" :aria-current="activeTab === tab.key ? 'page' : undefined"><AppIcon :name="tab.icon" :size="18" />{{ t(tab.label) }}</RouterLink></nav>
    <template v-if="isDemo">
      <div v-if="applied" class="notice notice-success" role="status"><AppIcon name="check" :size="18" />{{ t('applied') }}</div>
      <section v-if="activeTab === 'progress'" class="studio-panel" aria-labelledby="progress-heading">
        <div class="panel-heading"><h2 id="progress-heading">{{ t('editProgress') }}</h2><p>{{ t('editingHint') }}</p></div>
        <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState" :error="state.editionsError" @retry="loadEditions(true)" />
        <ContentState v-else-if="!state.editions.length" :title="t('noCourses')" :note="t('noCoursesNote')" />
        <template v-else><label class="course-select">{{ t('chooseCourse') }}<select :value="editionId" @change="changeCourse"><option v-for="course in state.editions" :key="course.id" :value="course.id">{{ course.course_name }} · {{ course.edition_label }}</option></select></label>
          <ContentState v-if="state.itemStates[editionId] !== 'ready'" :state="state.itemStates[editionId] || 'loading'" :error="state.itemErrors[editionId]" @retry="prepareCourse(editionId)" />
          <ContentState v-else-if="!editingItems.length" :title="t('noItems')" :note="t('noItemsNote')" />
          <template v-else><div v-for="kind in LEARNING_KINDS" :key="kind" class="edit-group"><h3>{{ t(kind) }}<span>{{ editingItems.filter(item => item.kind === kind).length }}</span></h3><div v-for="item in editingItems.filter(item => item.kind === kind)" :key="item.id" class="edit-row" :class="{ 'is-outdated': item.is_outdated }"><label :for="`status-${item.id}`"><small v-if="item._group" class="item-parent">{{ item._group }}</small>{{ item.title }}<OutdatedBadge v-if="item.is_outdated" /></label><div class="edit-control"><StatusBadge :status="statuses[item.id] || item.status" /><select :id="`status-${item.id}`" v-model="statuses[item.id]" @change="applied = false"><option v-for="status in ['not_started', 'in_progress', 'completed']" :key="status" :value="status">{{ t(status) }}</option></select></div></div><p v-if="!editingItems.some(item => item.kind === kind)" class="muted small">{{ t('emptyKind') }}</p></div>
            <div class="form-actions"><span class="small muted" aria-live="polite">{{ progressDirty ? t('unapplied') : '' }}</span><button class="button button-secondary" :disabled="!progressDirty" @click="resetStatuses">{{ t('discard') }}</button><button class="button button-primary" :disabled="!progressDirty" @click="applyStatuses">{{ t('applyPreview') }}<AppIcon name="check" :size="16" /></button></div>
          </template>
        </template>
      </section>
      <section v-else-if="activeTab === 'projects'" class="studio-panel" aria-labelledby="selection-heading"><div class="panel-heading"><h2 id="selection-heading">{{ t('selectProjects') }}</h2><p>{{ t('projectSelectionHint') }}</p></div><p class="selection-count">{{ t('selectedCount', { count: selections.length }) }}</p><div class="repo-selection"><label v-for="repo in state.repositories" :key="repo.id" class="repo-choice" :class="{ selected: selections.includes(repo.id) }"><input v-model="selections" type="checkbox" :value="repo.id" @change="applied = false" /><AppIcon name="folder" :size="23" /><span><strong>{{ repo.name }}</strong><span>{{ repo.description?.[locale] || t('noDescription') }}</span></span><span class="tag subtle">{{ t('repoSample') }}</span></label></div><div class="form-actions"><span class="small muted" aria-live="polite">{{ projectsDirty ? t('unapplied') : '' }}</span><button class="button button-secondary" :disabled="!projectsDirty" @click="resetSelections">{{ t('discard') }}</button><button class="button button-primary" :disabled="!projectsDirty" @click="applySelections">{{ t('applyPreview') }}<AppIcon name="check" :size="16" /></button></div></section>
      <p v-else-if="activeTab === 'friends'" class="notice" role="status">{{ t('friendsApiOnly') }}</p>
      <ImportPreview v-else @dirty="importDirty = $event" />
    </template>
    <template v-else>
      <StudioAuth ref="authPanel" :blocked="apiSaving" @state="authState = $event" @busy="authBusy = $event" />
      <template v-if="activeTab === 'projects'">
        <StudioRepositories v-if="authState === 'authenticated'" :locked="authBusy" @saving="apiSaving = $event" @unauthorized="authPanel.checkSession()" />
      </template>
      <template v-else-if="activeTab === 'import'">
        <StudioCourseImport v-if="editorOpened" :authenticated="authState === 'authenticated'" :locked="authBusy" @saving="apiSaving = $event" @unauthorized="authPanel.checkSession()" />
      </template>
      <StudioFriends v-else-if="activeTab === 'friends'" :authenticated="authState === 'authenticated'" :locked="authBusy" @dirty="apiDirty = $event" @saving="apiSaving = $event" @unauthorized="authPanel.checkSession()" />
      <StudioProgress v-else-if="editorOpened" :authenticated="authState === 'authenticated'" :locked="authBusy" @dirty="apiDirty = $event" @saving="apiSaving = $event" @unauthorized="authPanel.checkSession()" />
    </template>
  </div>
</template>
