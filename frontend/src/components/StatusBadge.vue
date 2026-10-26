<script setup>
import { useLanguage } from '../composables/useLanguage.js'
defineProps({ status: { type: String, required: true } })
const { t } = useLanguage()
</script>
<template><span class="status-badge" :class="status"><span class="status-mark" aria-hidden="true" />{{ t(status) }}</span></template>
