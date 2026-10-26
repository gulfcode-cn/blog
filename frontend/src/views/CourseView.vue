<script setup>
import { computed, onMounted } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import ContentState from '../components/ContentState.vue'
import AppIcon from '../components/AppIcon.vue'
const route = useRoute()
const { state, loadEditions } = useBlog()
const { t } = useLanguage()
const course = computed(() => /^\d+$/.test(String(route.params.id)) ? state.editions.find((item) => item.id === Number(route.params.id)) : null)
onMounted(() => loadEditions())
</script>
<template>
  <div class="standalone-page"><RouterLink class="text-link" to="/"><AppIcon name="back" :size="16" />{{ t('backHome') }}</RouterLink>
    <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState === 'idle' ? 'loading' : state.editionsState" :error="state.editionsError" @retry="loadEditions(true)" />
    <div v-else-if="course" class="placeholder-panel"><span class="large-icon"><AppIcon name="book" :size="38" /></span><p class="eyebrow">{{ course.edition_label }}</p><h1>{{ course.course_name }}</h1><h2>{{ t('contentSoon') }}</h2><p>{{ t('courseSoonNote') }}</p><RouterLink class="button button-primary" to="/#learning">{{ t('courseChecklist') }}<AppIcon name="arrow" :size="17" /></RouterLink></div>
    <div v-else class="placeholder-panel"><span class="error-number">404</span><h1>{{ t('not_found') }}</h1><RouterLink class="button button-primary" to="/">{{ t('backHome') }}</RouterLink></div>
  </div>
</template>
