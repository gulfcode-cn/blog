<script setup>
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { parseDraft, validateDraft, previewDifference, MAX_DRAFT_BYTES, DraftError } from '../lib/import-preview.js'
import AppIcon from './AppIcon.vue'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'
const emit = defineEmits(['dirty'])
const { state, loadEditions, loadItems, importDemoDraft } = useBlog()
const { t } = useLanguage()
const stage = ref('choose')
const draft = ref(null)
const error = ref(null)
const dragging = ref(false)
const busy = ref(false)
const fileInput = ref(null)
const successId = ref(null)
const existing = computed(() => state.editions.find((edition) => edition.source_url === draft.value?.source_url?.trim()))
const validation = computed(() => {
  if (!draft.value) return { value: null, error: null }
  try { return { value: validateDraft(draft.value), error: null } } catch (cause) { return { value: null, error: cause } }
})
const difference = computed(() => validation.value.value
  ? previewDifference(validation.value.value, state.itemLists[existing.value?.id] || []) : null)
const missingLinks = computed(() => draft.value?.items.filter((item) => !item.source_url).length || 0)
const message = (cause) => t(cause.code || 'draft_read', { row: cause.row })
watch(stage, (value) => emit('dirty', value === 'review'))
watch(() => existing.value?.id, (id) => { if (id) loadItems(id) })

async function prepare(text) {
  const parsed = parseDraft(text)
  await loadEditions()
  const edition = state.editions.find((item) => item.source_url === parsed.source_url)
  if (edition) await loadItems(edition.id)
  draft.value = parsed
  error.value = null
  stage.value = 'review'
}

async function readFile(file) {
  dragging.value = false
  if (!file || busy.value) return
  busy.value = true
  error.value = null
  try {
    if (file.size > MAX_DRAFT_BYTES) throw new DraftError('draft_size')
    await prepare(await file.text())
  } catch (cause) { error.value = cause } finally {
    busy.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

async function loadExample() {
  busy.value = true
  error.value = null
  try {
    const response = await fetch('/examples/course-plan.json')
    if (!response.ok) throw new DraftError('draft_read')
    await prepare(await response.text())
  } catch (cause) { error.value = cause } finally { busy.value = false }
}

function cancel() {
  draft.value = null
  error.value = null
  stage.value = 'choose'
}

async function confirm() {
  if (!validation.value.value || busy.value) return
  busy.value = true
  try {
    if (existing.value) await loadItems(existing.value.id)
    successId.value = importDemoDraft(validation.value.value)
    stage.value = 'success'
  } catch (cause) { error.value = cause } finally { busy.value = false }
}
</script>

<template>
  <section class="import-panel" aria-labelledby="import-title">
    <div class="panel-heading"><h2 id="import-title">{{ t('importTitle') }}</h2><p>{{ t('importIntro') }}</p></div>
    <ol class="import-steps" :aria-label="t('importPlan')"><li v-for="(step, index) in ['choose', 'review', 'success']" :key="step" :class="{ active: stage === step }" :aria-current="stage === step ? 'step' : undefined"><span>{{ index + 1 }}</span>{{ t(`importStep${index + 1}`) }}</li></ol>
    <div v-if="error" class="notice notice-error" role="alert"><AppIcon name="info" :size="18" /><span>{{ message(error) }}</span></div>
    <template v-if="stage === 'choose'">
      <div class="drop-zone" :class="{ dragging }" @dragover.prevent="dragging = true" @dragleave.prevent="dragging = false" @drop.prevent="readFile($event.dataTransfer.files[0])">
        <span class="upload-icon"><AppIcon name="upload" :size="32" /></span><h3>{{ t('dropFile') }}</h3><p>{{ t('fileHint') }}</p>
        <input ref="fileInput" class="visually-hidden" type="file" accept=".json,application/json" tabindex="-1" :aria-label="t('chooseFile')" @change="readFile($event.target.files[0])" />
        <button class="button button-primary" :disabled="busy" @click="fileInput.click()">{{ t(busy ? 'loading' : 'chooseFile') }}</button>
      </div>
      <div class="example-actions"><button class="text-link" :disabled="busy" @click="loadExample">{{ t('useExample') }}<AppIcon name="arrow" :size="15" /></button><a href="/examples/course-plan.json" download class="text-link"><AppIcon name="download" :size="16" />{{ t('downloadExample') }}</a></div>
      <p class="small muted format-note">{{ t('prototypeFormat') }}</p>
    </template>
    <template v-else-if="stage === 'review'">
      <div class="import-metadata"><label>{{ t('courseName') }}<input v-model="draft.course_name" required /></label><label>{{ t('editionLabel') }}<input v-model="draft.edition_label" required /></label><label class="full-width">{{ t('sourceUrl') }}<input v-model="draft.source_url" type="url" required /></label></div>
      <div class="import-summary"><span v-for="kind in LEARNING_KINDS" :key="kind">{{ t(kind) }} <strong>{{ draft.items.filter(item => item.kind === kind).length }}</strong></span></div>
      <div class="notice"><AppIcon name="info" :size="18" /><div><p>{{ t(existing ? 'importExisting' : 'importNew') }}</p><div v-if="difference && existing" class="diff-summary"><span>{{ t('diffAdded', { count: difference.added }) }}</span><span>{{ t('diffChanged', { count: difference.changed }) }}</span><span>{{ t('diffPreserved', { count: difference.preserved }) }}</span></div><p v-if="difference?.retained" class="small">{{ t('diffRetained', { count: difference.retained }) }}</p></div></div>
      <p v-if="missingLinks" class="review-warning"><AppIcon name="info" :size="16" />{{ t('missingLinks', { count: missingLinks }) }}</p>
      <div v-if="draft.groups.length" class="group-editor"><label v-for="group in draft.groups" :key="group.key">{{ t('itemGroup') }} · {{ group.key }}<input v-model="group.title" /></label><p class="small muted">{{ t('noDoubleCount') }}</p></div>
      <ol class="import-items"><li v-for="(item, index) in draft.items" :key="item.key"><div class="import-item-top"><span class="row-number">{{ String(index + 1).padStart(2, '0') }}</span><label>{{ t('itemTitle') }}<input v-model="item.title" /></label><label>{{ t('itemKind') }}<select v-model="item.kind"><option v-for="kind in LEARNING_KINDS" :key="kind" :value="kind">{{ t(kind) }}</option></select></label><button class="icon-button remove-item" :aria-label="t('removeItem', { row: index + 1 })" @click="draft.items.splice(index, 1)"><AppIcon name="close" :size="17" /></button></div><div class="import-item-bottom"><label>{{ t('itemLink') }}<input v-model="item.source_url" type="url" placeholder="https://…" /></label><label v-if="draft.groups.length">{{ t('itemGroup') }}<select v-model="item.group_key"><option value="">{{ t('noGroup') }}</option><option v-for="group in draft.groups" :key="group.key" :value="group.key">{{ group.title }}</option></select></label></div></li></ol>
      <p v-if="validation.error" class="notice notice-error" role="alert">{{ message(validation.error) }}</p>
      <div class="form-actions"><button class="button button-secondary" @click="cancel">{{ t('cancelImport') }}</button><button class="button button-primary" :disabled="!validation.value || busy" @click="confirm">{{ t('applyPreview') }}<AppIcon name="check" :size="16" /></button></div>
    </template>
    <div v-else class="import-success" role="status"><span class="success-icon"><AppIcon name="check" :size="34" /></span><h2>{{ t('importSuccess') }}</h2><p>{{ draft.course_name }} · {{ draft.edition_label }}</p><p class="muted">{{ t('importSuccessNote') }}</p><div class="hero-actions"><RouterLink class="button button-primary" to="/learning">{{ t('learning') }}</RouterLink><button class="button button-secondary" @click="cancel">{{ t('importAnother') }}</button></div></div>
  </section>
</template>
