<script setup>
import { RouterLink } from 'vue-router'
import { useLanguage } from '../composables/useLanguage.js'
const { t } = useLanguage()
</script>
<template><div class="standalone-page placeholder-panel"><span class="error-number">404</span><h1>{{ t('pageMissing') }}</h1><p>{{ t('pageMissingNote') }}</p><RouterLink to="/" class="button button-primary">{{ t('backHome') }}</RouterLink></div></template>
