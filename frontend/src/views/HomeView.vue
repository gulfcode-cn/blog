<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { site } from '../config/site.js'
import { safeExternalUrl } from '../lib/urls.js'
import AppIcon from '../components/AppIcon.vue'
import ContentState from '../components/ContentState.vue'
import CourseCard from '../components/CourseCard.vue'
import ContributionCalendar from '../components/ContributionCalendar.vue'
const { state, isDemo, loadEditions, selectedRepositories } = useBlog()
const { t, locale } = useLanguage()
const avatarFailed = ref(false)
onMounted(() => loadEditions())
</script>

<template>
  <div class="home-view">
  <section class="hero" aria-labelledby="hero-title">
    <div class="hero-copy">
      <div class="profile-line"><div class="avatar"><img v-if="site.avatarUrl && !avatarFailed" :src="site.avatarUrl" :alt="site.name" width="72" height="72" @error="avatarFailed = true" /><span v-else>{{ site.name.slice(0, 1).toUpperCase() }}</span></div><h1 id="hero-title">{{ site.name }}</h1></div>
      <p class="hero-intro">{{ site.bio[locale] }}</p>
      <div class="hero-actions"><RouterLink to="/#learning" class="button button-primary">{{ t('browseLearning') }}<AppIcon name="arrow" :size="17" /></RouterLink><a v-if="site.githubUsername" class="hero-github" :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer"><AppIcon name="github" :size="18" />GitHub<AppIcon name="external" :size="14" /></a></div>
      <div class="profile-links"><span>Go</span><span>SQLite</span><span>Vue</span></div>
    </div>
  </section>

  <section id="learning" class="home-section" aria-labelledby="learning-title">
    <div class="section-heading"><h2 id="learning-title">{{ t('learningTitle') }}</h2><div class="section-aside"><span v-if="state.editionsState === 'ready'">{{ t('learningCount', { count: state.editions.length }) }}</span><span v-if="isDemo" class="tag">{{ t('demoShort') }}</span></div></div>
    <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState === 'idle' ? 'loading' : state.editionsState" :error="state.editionsError" @retry="loadEditions(true)" />
    <ContentState v-else-if="!state.editions.length" :title="t('noCourses')" :note="t('noCoursesNote')" />
    <div v-else class="course-list"><CourseCard v-for="(course, index) in state.editions" :key="course.id" :course="course" :index="index" /></div>
    <p v-if="state.editions.length" class="section-note">{{ t('progressPending') }}</p>
  </section>

  <section id="projects" class="home-section" aria-labelledby="projects-title">
    <div class="section-heading"><h2 id="projects-title">{{ t('projectTitle') }}</h2><span v-if="isDemo" class="tag">{{ t('demoShort') }}</span></div>
    <ContentState v-if="!selectedRepositories.length" :title="t('noProjects')" :note="t('noProjectsNote')" icon="folder" />
    <div v-else class="project-grid"><article v-for="repo in selectedRepositories" :key="repo.id" :id="`project-${repo.id}`" class="project-card"><div class="project-emblem" aria-hidden="true"><AppIcon :name="repo.language === 'Markdown' ? 'book' : 'code'" :size="32" /></div><h3>{{ repo.name }}</h3><p>{{ repo.description?.[locale] || t('noDescription') }}</p><div class="project-footer"><span class="project-tags">{{ repo.tags.join(' / ') }}</span><a v-if="safeExternalUrl(repo.url)" :href="safeExternalUrl(repo.url)" target="_blank" rel="noopener noreferrer" class="text-link">{{ t('openRepo') }}<AppIcon name="external" :size="14" /></a><span v-else class="muted small">{{ t('repoUnlinked') }}</span></div></article></div>
  </section>

  <section id="activity" class="home-section" aria-labelledby="activity-title">
    <div class="section-heading"><h2 id="activity-title">{{ t('activityTitle') }}</h2><a v-if="site.githubUsername" class="text-link" :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer">{{ t('github') }}<AppIcon name="external" :size="14" /></a></div>
    <ContributionCalendar v-if="isDemo" />
    <ContentState v-else :title="t('noActivity')" :note="t('noActivityNote')" icon="activity" />
  </section>
  </div>
</template>
