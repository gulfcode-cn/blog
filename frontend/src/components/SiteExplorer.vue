<script setup>
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { isNavigationFailure, NavigationFailureType, useRouter } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { site } from '../config/site.js'
import AppIcon from './AppIcon.vue'

const emit = defineEmits(['open-change'])
const router = useRouter()
const { state, isDemo, loadEditions, selectedRepositories } = useBlog()
const { t, locale } = useLanguage()
const dialog = ref(null)
const panel = ref(null)
const search = ref(null)
const visible = ref(false)
const query = ref('')
const navigating = ref(false)
let closeTimer
let afterClose
let previousOverflow = ''

const navigation = [
  { label: 'home', icon: 'grid', to: '/' },
  { label: 'learning', icon: 'book', to: '/#learning' },
  { label: 'projects', icon: 'code', to: '/#projects' },
  { label: 'activity', icon: 'activity', to: '/#activity' },
]
const normalize = value => value.normalize('NFKC').toLocaleLowerCase().trim()
const tokens = computed(() => normalize(query.value).split(/\s+/).filter(Boolean))
const entries = computed(() => [
  ...state.editions.map(course => ({
    key: `course-${course.id}`, title: course.course_name, detail: course.edition_label,
    type: 'searchCourse', icon: 'book', to: `/courses/${course.id}`,
    text: `${course.course_name} ${course.edition_label}`,
  })),
  ...selectedRepositories.value.map(repo => ({
    key: `repo-${repo.id}`, title: repo.name, detail: repo.description?.[locale.value] || t('noDescription'),
    type: 'searchProject', icon: 'code', to: `/#project-${repo.id}`,
    text: `${repo.name} ${Object.values(repo.description || {}).join(' ')} ${repo.tags.join(' ')}`,
  })),
])
const matches = computed(() => tokens.value.length ? entries.value.filter(entry => tokens.value.every(token => normalize(entry.text).includes(token))) : [])

function finishClose() {
  clearTimeout(closeTimer)
  if (!dialog.value?.open) return
  dialog.value.close()
  document.body.style.overflow = previousOverflow
  emit('open-change', false)
  query.value = ''
  afterClose?.()
  afterClose = undefined
}
function close(callback) {
  if (!dialog.value?.open) return
  afterClose = typeof callback === 'function' ? callback : undefined
  visible.value = false
  clearTimeout(closeTimer)
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) finishClose()
  else closeTimer = setTimeout(finishClose, 380)
}
function onTransitionEnd(event) {
  if (event.target === panel.value && event.propertyName === 'transform' && !visible.value) finishClose()
}
async function open(mode = 'navigation') {
  if (dialog.value.open) {
    clearTimeout(closeTimer)
    afterClose = undefined
    visible.value = true
    search.value.focus()
    return
  }
  previousOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  dialog.value.showModal()
  emit('open-change', true)
  loadEditions()
  await nextTick()
  panel.value.getBoundingClientRect()
  visible.value = true
  if (mode === 'search') search.value.focus()
  else panel.value.querySelector('.explorer-close')?.focus()
}
async function navigate(to) {
  if (navigating.value) return
  navigating.value = true
  try {
    const failure = await router.push(to)
    // Respect the existing unsaved-edit guard: cancellation leaves this panel open.
    if (!failure || isNavigationFailure(failure, NavigationFailureType.duplicated)) {
      close(() => document.querySelector('main')?.focus({ preventScroll: true }))
    }
  } finally { navigating.value = false }
}
function submit() { if (matches.value.length === 1) navigate(matches.value[0].to) }
onBeforeUnmount(() => { finishClose(); clearTimeout(closeTimer) })
defineExpose({ open })
</script>

<template>
  <dialog id="site-explorer" ref="dialog" class="site-explorer" :class="{ 'is-open': visible }" aria-labelledby="explorer-title" @cancel.prevent="close()">
    <div class="explorer-scrim" aria-hidden="true" @click="close()"></div>
    <aside ref="panel" class="explorer-panel" @transitionend="onTransitionEnd">
      <div class="explorer-heading"><h2 id="explorer-title">{{ site.name }}</h2><button class="explorer-close header-icon" :aria-label="t('closeExplorer')" @click="close()"><AppIcon name="close" /></button></div>
      <form class="explorer-search" role="search" @submit.prevent="submit">
        <AppIcon name="search" :size="19" /><label class="visually-hidden" for="site-search">{{ t('searchLabel') }}</label>
        <input id="site-search" ref="search" v-model="query" type="search" :placeholder="t('searchPlaceholder')" autocomplete="off" maxlength="120" aria-describedby="search-scope" />
      </form>
      <p id="search-scope" class="search-scope">{{ t(isDemo ? 'searchScopeDemo' : 'searchScopeApi') }}</p>
      <div class="explorer-content">
        <template v-if="!tokens.length">
          <p class="explorer-label">{{ t('exploreLabel') }}</p>
          <nav :aria-label="t('exploreLabel')" class="explorer-nav"><a v-for="item in navigation" :key="item.to" :href="item.to" @click.prevent="navigate(item.to)"><AppIcon :name="item.icon" :size="19" /><span>{{ t(item.label) }}</span><AppIcon name="arrow" :size="16" /></a></nav>
          <div v-if="isDemo" class="explorer-admin"><a href="/studio" @click.prevent="navigate('/studio')"><AppIcon name="settings" :size="18" />{{ t('studio') }}<span class="tag">{{ t('preview') }}</span></a></div>
        </template>
        <template v-else>
          <p class="explorer-label" role="status" aria-live="polite">{{ t('searchCount', { count: matches.length }) }}</p>
          <p v-if="state.editionsState === 'loading'" class="search-message" role="status">{{ t('loading') }}</p>
          <div v-if="state.editionsState === 'error'" class="search-message" role="alert"><p>{{ t('searchUnavailable') }}</p><button class="text-link" @click="loadEditions(true)">{{ t('retry') }}</button></div>
          <ul v-if="matches.length" class="search-results"><li v-for="item in matches" :key="item.key"><a :href="item.to" @click.prevent="navigate(item.to)"><span class="result-icon"><AppIcon :name="item.icon" :size="19" /></span><span class="result-copy"><span class="result-type">{{ t(item.type) }}</span><strong>{{ item.title }}</strong><span class="result-detail">{{ item.detail }}</span></span><AppIcon name="arrow" :size="16" /></a></li></ul>
          <div v-else-if="state.editionsState === 'ready'" class="search-empty"><AppIcon name="search" :size="30" /><p>{{ t('searchEmpty') }}</p><span>{{ t('searchEmptyHint') }}</span></div>
        </template>
      </div>
      <div class="explorer-footer"><span>{{ t('searchShortcut') }}</span><span><kbd>Esc</kbd> {{ t('closeShort') }}</span></div>
    </aside>
  </dialog>
</template>
