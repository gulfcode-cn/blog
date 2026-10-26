<script setup>
import { useLanguage } from '../composables/useLanguage.js'
import { safeExternalUrl } from '../lib/urls.js'
import AppIcon from './AppIcon.vue'
defineProps({ repo: Object })
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
</script>
<template>
  <article class="wk-readme">
    <div class="wk-readme-meta"><span>{{ ui('仓库创建于', 'Repository created') }} <time :datetime="repo.date">{{ repo.date }}</time></span></div>
    <h2>{{ repo.name }}</h2>
    <a v-if="safeExternalUrl(repo.url)" class="wk-repo-link" :href="safeExternalUrl(repo.url)" target="_blank" rel="noopener noreferrer"><AppIcon name="github" :size="19" /><span><strong>{{ ui('在 GitHub 打开仓库', 'Open repository on GitHub') }}</strong><small>{{ repo.url.replace('https://', '') }}</small></span><AppIcon name="external" :size="18" /></a>
    <div class="wk-readme-tags"><span v-for="tag in repo.tags" :key="tag">{{ tag }}</span></div>
    <h3>README</h3>
    <pre v-if="repo.readme" class="wk-readme-source">{{ repo.readme }}</pre>
    <p v-else>{{ ui('仓库根目录暂未提供 README，可以从下方目录或上方按钮查看项目源码。', 'This repository has no root README. Browse its source using the directory below or the button above.') }}</p>
    <h3>{{ ui('仓库目录', 'Repository files') }}</h3>
    <ul class="wk-repo-files"><li v-for="file in repo.files" :key="file.name"><a :href="safeExternalUrl(file.url)" target="_blank" rel="noopener noreferrer"><AppIcon :name="file.type === 'dir' ? 'folder' : 'file'" :size="16" />{{ file.name }}<AppIcon name="external" :size="12" /></a></li></ul>
    <p class="wk-readme-source-note">{{ ui('公开仓库快照 · 2026-10-26', 'Public repository snapshot · 2026-10-26') }}</p>
  </article>
</template>
