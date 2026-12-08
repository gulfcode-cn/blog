<script setup>
import { computed, nextTick, ref, shallowRef, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { getEditions, importCourseFile } from '../lib/api.js'
import { MAX_DRAFT_BYTES } from '../lib/import-preview.js'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'
import { safeExternalUrl } from '../lib/urls.js'

const props = defineProps({ authenticated: Boolean, locked: Boolean })
const emit = defineEmits(['saving', 'unauthorized'])
const { t } = useLanguage()
const { state, loadEditions, loadItems } = useBlog()
const fileInput = ref(null)
const previewHeading = ref(null)
const errorNotice = ref(null)
const preview = shallowRef(null)
const reading = ref(false)
const saving = ref(false)
const result = ref('')
const error = ref('')
const validation = shallowRef(null)
const fileBusy = computed(() => reading.value || saving.value)
const submitDisabled = computed(() => !props.authenticated || props.locked || fileBusy.value)
const missingLinks = computed(() => preview.value?.plan.items.filter(item => !item.source_url.trim()).length || 0)
const counts = computed(() => LEARNING_KINDS.map(kind => ({
  kind, count: preview.value?.plan.items.filter(item => item.kind.trim() === kind).length || 0,
})))
watch(saving, value => emit('saving', value), { flush: 'sync' })

const hasText = value => typeof value === 'string' && value.trim() !== ''

function canPreview(plan) {
  return plan?.format_version === 1 && hasText(plan.course_name) && hasText(plan.edition_label)
    && hasText(plan.source_url) && safeExternalUrl(plan.source_url.trim())
    && Array.isArray(plan.groups) && plan.groups.every(group => hasText(group?.title))
    && Array.isArray(plan.items) && plan.items.length >= 1 && plan.items.length <= 1000
    && plan.items.every(item => hasText(item?.title) && typeof item.kind === 'string'
      && LEARNING_KINDS.includes(item.kind.trim()) && typeof item.source_url === 'string')
    && Array.isArray(plan.review_notes) && plan.review_notes.every(hasText)
}

function clearPreview() {
  preview.value = null
  result.value = ''
  error.value = ''
  validation.value = null
}

async function chooseFile(event) {
  const input = event.target
  const file = input.files[0]
  input.value = ''
  // Closing the picker can give the window focus and start an auth check before change fires.
  if (!file || fileBusy.value) return
  clearPreview()

  reading.value = true
  try {
    if (file.size > MAX_DRAFT_BYTES) {
      error.value = 'courseImportTooLarge'
      return
    }
    const text = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(await file.arrayBuffer())
    const plan = JSON.parse(text)
    if (canPreview(plan)) preview.value = { file, plan }
    else error.value = 'courseImportShape'
  } catch {
    error.value = 'draft_json'
  } finally {
    reading.value = false
    await nextTick()
    const feedback = preview.value ? previewHeading.value : errorNotice.value
    feedback?.focus()
  }
}

function importError(cause) {
  if (cause.status === 401) {
    emit('unauthorized')
    return 'adminSessionExpired'
  }
  if (cause.status === 400) {
    validation.value = cause.validation || null
    return 'courseImportRejected'
  }
  if (cause.status === 413) return 'courseImportTooLarge'
  return 'courseImportUnconfirmed'
}

async function confirm() {
  if (submitDisabled.value || !preview.value || result.value) return
  const { file, plan } = preview.value
  const source = plan.source_url.trim()
  error.value = ''
  validation.value = null
  saving.value = true
  try {
    const editions = await getEditions().catch(() => null)
    if (!editions) {
      error.value = 'courseImportCheckFailed'
      return
    }
    if (editions.some(edition => edition.source_url === source)) {
      error.value = 'courseImportKnown'
      return
    }
    const saved = await importCourseFile(file)
    await loadEditions(true)
    if (saved === 'updated') {
      const edition = state.editions.find(row => row.source_url === source)
      if (edition) await loadItems(edition.id, true)
    }
    result.value = saved
  } catch (cause) {
    error.value = importError(cause)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="studio-course-import" aria-labelledby="course-import-heading">
    <div class="panel-heading">
      <h2 id="course-import-heading">{{ t('importTitle') }}</h2>
      <p>{{ t('courseImportIntro') }}</p>
    </div>
    <p v-if="!authenticated" class="notice notice-error" role="status">{{ t('adminEditorLocked') }}</p>
    <div v-if="error" ref="errorNotice" class="notice notice-error" role="alert" tabindex="-1">
      <div>
        <p>{{ t(error) }}</p>
        <p v-if="validation"><code>{{ validation.field }}</code> — {{ validation.message }}</p>
      </div>
    </div>

    <div v-if="result" class="import-success" role="status">
      <h3>{{ t(`courseImport_${result}`) }}</h3>
      <p>{{ preview.plan.course_name }} · {{ preview.plan.edition_label }}</p>
      <div class="hero-actions">
        <RouterLink class="button button-primary" to="/learning">{{ t('courseImportLearning') }}</RouterLink>
        <button type="button" class="button button-secondary" :disabled="fileBusy" @click="clearPreview">{{ t('importAnother') }}</button>
      </div>
    </div>

    <template v-else>
      <div class="course-file-picker">
        <input ref="fileInput" class="visually-hidden" type="file" accept=".json,application/json" tabindex="-1" :disabled="fileBusy" aria-hidden="true" @change="chooseFile" />
        <button type="button" class="button button-secondary" :disabled="!authenticated || fileBusy" aria-describedby="course-import-file-hint" @click="fileInput.click()">{{ t(reading ? 'loading' : 'chooseFile') }}</button>
        <p id="course-import-file-hint" class="small muted">{{ t('courseImportFileHint') }}</p>
      </div>
      <section v-if="preview" class="course-file-preview" aria-labelledby="course-file-title">
        <h3 id="course-file-title" ref="previewHeading" tabindex="-1">{{ preview.plan.course_name }}</h3>
        <p>{{ preview.plan.edition_label }}</p>
        <p class="small muted">{{ preview.file.name }}</p>
        <p><a class="text-link" :href="safeExternalUrl(preview.plan.source_url.trim())" target="_blank" rel="noopener noreferrer">{{ preview.plan.source_url.trim() }}</a></p>
        <ul class="import-summary">
          <li v-for="{ kind, count } in counts" :key="kind">{{ t(kind) }} <strong>{{ count }}</strong></li>
        </ul>
        <p v-if="missingLinks" class="review-warning">{{ t('missingLinks', { count: missingLinks }) }}</p>
        <div v-if="preview.plan.groups.length">
          <h4>{{ t('itemGroup') }}</h4>
          <ul><li v-for="(group, index) in preview.plan.groups" :key="index">{{ group.title }}</li></ul>
        </div>
        <div v-if="preview.plan.review_notes.length">
          <h4>{{ t('courseImportNotes') }}</h4>
          <ul><li v-for="(note, index) in preview.plan.review_notes" :key="index">{{ note }}</li></ul>
        </div>
        <div class="form-actions">
          <button type="button" class="button button-secondary" :disabled="saving" @click="clearPreview">{{ t('cancelImport') }}</button>
          <button type="button" class="button button-primary" :disabled="submitDisabled" @click="confirm">{{ t(saving ? 'courseImportSending' : 'courseImportConfirm') }}</button>
        </div>
      </section>
    </template>
  </section>
</template>
