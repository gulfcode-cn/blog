<script setup>
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { getAdminRepositories, syncRepositories, toggleRepository } from '../lib/api.js'
import { useLanguage } from '../composables/useLanguage.js'
import ContentState from './ContentState.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({ locked: Boolean })
const emit = defineEmits(['saving', 'unauthorized'])
const { t } = useLanguage()
const repos = ref([])
const listState = ref('loading')
const readError = ref('')
const pending = ref('')
const notice = ref('')
const writeFailed = computed(() => ['repoWriteUnconfirmed', 'repoSyncFailed'].includes(notice.value))
const disabled = computed(() => props.locked || !!pending.value || listState.value !== 'ready')
const selectedCount = computed(() => repos.value.filter(repo => repo.selected).length)
let active = true

async function readList() {
  try {
    const rows = await getAdminRepositories()
    if (!active) return
    repos.value = rows
    listState.value = 'ready'
  } catch (error) {
    if (!active) return
    listState.value = 'error'
    readError.value = error.status === 404 ? 'request_failed' : error.code
    if (error.status === 401) emit('unauthorized')
  }
}

async function retryRead() {
  if (listState.value === 'loading' || pending.value) return
  listState.value = 'loading'
  notice.value = ''
  await readList()
}

async function change(id) {
  if (disabled.value) return
  const syncing = id === undefined
  pending.value = syncing ? 'sync' : 'selection'
  notice.value = ''
  emit('saving', true)
  try {
    if (syncing) await syncRepositories()
    else await toggleRepository(id)
    notice.value = syncing ? 'reposSynced' : 'repoSelectionSaved'
  } catch (error) {
    if (!active) return
    if (error.status === 401) {
      listState.value = 'error'
      readError.value = 'adminSessionExpired'
      emit('unauthorized')
      return
    }
    notice.value = syncing && error.status === 500 ? 'repoSyncFailed' : 'repoWriteUnconfirmed'
  } finally {
    // PATCH 会翻转一次。响应丢失时只重读，不重发写请求。
    if (active && notice.value) await readList()
    pending.value = ''
    if (active) emit('saving', false)
  }
}

function select(repo, event) {
  event.target.checked = repo.selected
  change(repo.id)
}

onMounted(readList)
onBeforeUnmount(() => { active = false; emit('saving', false) })
</script>

<template>
  <section class="studio-panel" aria-labelledby="repos-heading" :aria-busy="!!pending || listState === 'loading'">
    <div class="panel-heading"><h2 id="repos-heading">{{ t('selectProjects') }}</h2><p>{{ t('liveSelectionHint') }}</p></div>
    <div class="repo-toolbar">
      <button class="button button-secondary" :disabled="disabled" @click="change()"><AppIcon name="github" :size="18" />{{ t(pending === 'sync' ? 'syncingRepos' : 'syncRepos') }}</button>
      <span v-if="listState === 'ready'" class="small muted">{{ t('selectedCount', { count: selectedCount }) }}</span>
    </div>
    <p v-if="notice && !pending" :role="writeFailed ? 'alert' : 'status'" :class="writeFailed ? 'notice-error' : 'notice-success'">{{ t(notice) }}</p>
    <ContentState v-if="listState !== 'ready'" :state="listState" :error="readError" @retry="retryRead" />
    <ContentState v-else-if="!repos.length" :title="t('noSyncedRepos')" :note="t('syncReposHint')" icon="folder" />
    <div v-else class="repo-selection">
      <label v-for="repo in repos" :key="repo.id" class="repo-choice" :class="{ selected: repo.selected }">
        <input type="checkbox" :aria-label="repo.name" :checked="repo.selected" :disabled="disabled" @change="select(repo, $event)" />
        <AppIcon name="folder" :size="23" />
        <span><strong>{{ repo.name }}</strong><span>{{ repo.description || t('noDescription') }}</span></span>
        <small v-if="repo.language" class="tag subtle">{{ repo.language }}</small>
      </label>
    </div>
  </section>
</template>
