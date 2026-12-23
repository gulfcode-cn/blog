<script setup>
import OutdatedBadge from './OutdatedBadge.vue'
import { useLanguage } from '../composables/useLanguage.js'
import AppIcon from './AppIcon.vue'
defineProps({ results: Array, loading: Boolean, incomplete: Boolean })
defineEmits(['select', 'retry'])
const { locale, t } = useLanguage()
</script>
<template>
  <div class="wk-search-results" :aria-label="locale === 'zh' ? '当前页搜索结果' : 'Current page search results'" :aria-busy="loading">
    <p v-if="loading || !incomplete || results.length" class="wk-search-summary" role="status">{{ loading ? t('loading') : `${results.length} ${locale === 'zh' ? '条结果 · 当前栏目' : 'results · current section'}` }}</p>
    <div v-if="incomplete" class="wk-search-error" role="alert"><p>{{ locale === 'zh' ? '部分内容未能读取，搜索结果不完整。' : 'Some content could not be loaded. Results are incomplete.' }}</p><button @click="$emit('retry')">{{ t('retry') }}</button></div>
    <ul><li v-for="result in results" :key="result.key"><button :data-result-type="result.type" :class="{ 'is-outdated': result.isOutdated }" @click="$emit('select', result, $event)"><AppIcon :name="['course', 'group'].includes(result.type) ? 'folder' : 'file'" :size="15" /><span><strong class="learning-item-title">{{ result.title }}</strong><OutdatedBadge v-if="result.isOutdated" /><small>{{ result.detail }}</small></span><AppIcon name="arrow" :size="13" /></button></li></ul>
    <p v-if="!results.length && !loading && !incomplete" class="wk-directory-empty">{{ t('searchEmpty') }}</p>
  </div>
</template>
