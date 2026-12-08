<script setup>
import { watchEffect } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { site } from './config/site.js'
import { useLanguage } from './composables/useLanguage.js'
import { useTheme } from './composables/useTheme.js'
import AppIcon from './components/AppIcon.vue'
const { t, locale, toggleLanguage } = useLanguage()
const { theme, toggleTheme } = useTheme()
const route = useRoute()
watchEffect(() => {
  if (!route.matched.length) return
  document.documentElement.toggleAttribute('data-workspace', !!route.meta.workspace)
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', route.meta.workspace
    ? (theme.value === 'dark' ? '#0c191b' : '#eaf0e7')
    : (theme.value === 'dark' ? '#101114' : '#f5f5f7'))
  const section = route.meta.workspace ? (route.params.section || 'home') : route.path.startsWith('/studio') ? t('studio') : t('siteTitle')
  document.title = route.meta.workspace && section === 'home' ? site.filing.siteName : `${site.name} · ${section}`
  document.querySelector('meta[name="description"]')?.setAttribute('content', site.bio[locale.value])
  document.querySelector('meta[property="og:description"]')?.setAttribute('content', site.bio[locale.value])
})
</script>

<template>
  <RouterView v-if="route.meta.workspace" />
  <template v-else>
  <a class="skip-link" href="#main-content">{{ t('skip') }}</a>
  <header class="site-header"><div class="header-inner">
    <RouterLink to="/" class="brand" :aria-label="`${site.name} · ${t('home')}`">{{ site.name }}</RouterLink>
    <nav class="main-nav" :aria-label="t('home')"><RouterLink to="/learning">{{ t('learning') }}</RouterLink><RouterLink to="/project">{{ t('projects') }}</RouterLink></nav>
    <div class="header-actions"><button class="theme-button" :aria-label="t(theme === 'light' ? 'switchDark' : 'switchLight')" :title="t(theme === 'light' ? 'switchDark' : 'switchLight')" @click="toggleTheme"><AppIcon :name="theme === 'light' ? 'sun' : 'moon'" :size="20" /></button><button class="language-button" :aria-label="t('language')" @click="toggleLanguage"><span :class="{ current: locale === 'zh' }">中</span><span class="language-divider">/</span><span :class="{ current: locale === 'en' }">EN</span></button></div>
  </div></header>
  <main id="main-content" class="site-main" tabindex="-1"><RouterView /></main>
  </template>
</template>
