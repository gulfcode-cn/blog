<script setup>
import { onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { site } from './config/site.js'
import { useLanguage } from './composables/useLanguage.js'
import { useTheme } from './composables/useTheme.js'
import { isDemo } from './composables/useBlog.js'
import AppIcon from './components/AppIcon.vue'
import SiteExplorer from './components/SiteExplorer.vue'
const { t, locale, toggleLanguage } = useLanguage()
const { theme, toggleTheme, finishThemeReveal } = useTheme()
const route = useRoute()
const explorer = ref(null)
const explorerOpen = ref(false)
function openExplorer(mode = 'navigation') {
  finishThemeReveal()
  explorer.value.open(mode)
}
function searchShortcut(event) {
  if (route.meta.workspace) return
  if (!event.isComposing && (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    openExplorer('search')
  }
}
onMounted(() => document.addEventListener('keydown', searchShortcut))
onBeforeUnmount(() => document.removeEventListener('keydown', searchShortcut))
watchEffect(() => {
  if (!route.matched.length) return
  document.documentElement.toggleAttribute('data-workspace', !!route.meta.workspace)
  const section = route.meta.workspace ? (route.params.section || 'home') : route.path.startsWith('/studio') ? t('studio') : t('siteTitle')
  document.title = `${site.name} · ${section}`
  document.querySelector('meta[name="description"]')?.setAttribute('content', site.bio[locale.value])
  document.querySelector('meta[property="og:description"]')?.setAttribute('content', site.bio[locale.value])
})
</script>

<template>
  <RouterView v-if="route.meta.workspace" />
  <template v-else>
  <a class="skip-link" href="#main-content">{{ t('skip') }}</a>
  <header class="site-header"><div class="header-inner">
    <button class="header-icon menu-button" :aria-label="t('openExplorer')" aria-controls="site-explorer" aria-haspopup="dialog" :aria-expanded="explorerOpen" @click="openExplorer()"><AppIcon name="menu" /></button>
    <RouterLink to="/" class="brand" :aria-label="`${site.name} · ${t('home')}`">{{ site.name }}</RouterLink>
    <nav class="main-nav" :aria-label="t('home')"><RouterLink to="/#learning">{{ t('learning') }}</RouterLink><RouterLink to="/#projects">{{ t('projects') }}</RouterLink><RouterLink to="/#activity">{{ t('activity') }}</RouterLink></nav>
    <div class="header-actions"><button class="header-icon search-button" :aria-label="t('searchLabel')" :title="t('searchShortcut')" aria-haspopup="dialog" @click="openExplorer('search')"><AppIcon name="search" :size="19" /></button><button class="theme-button" :aria-label="t(theme === 'light' ? 'switchDark' : 'switchLight')" :title="t(theme === 'light' ? 'switchDark' : 'switchLight')" @click="toggleTheme"><AppIcon :name="theme === 'light' ? 'sun' : 'moon'" :size="20" /></button><button class="language-button" :aria-label="t('language')" @click="toggleLanguage"><span :class="{ current: locale === 'zh' }">中</span><span class="language-divider">/</span><span :class="{ current: locale === 'en' }">EN</span></button></div>
  </div></header>
  <SiteExplorer ref="explorer" @open-change="explorerOpen = $event" />
  <main id="main-content" class="site-main" tabindex="-1"><RouterView /></main>
  <footer class="site-footer"><div><span class="footer-brand">© {{ new Date().getFullYear() }} {{ site.name }}</span><p>{{ t(isDemo ? 'footerNote' : 'apiNotice') }}</p></div><a v-if="site.githubUsername" class="text-link" :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer" :aria-label="t('github')">GitHub<AppIcon name="external" :size="14" /></a></footer>
  </template>
</template>
