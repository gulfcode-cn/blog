import { createApp, nextTick } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import NotFoundView from './views/NotFoundView.vue'
import './style.css'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/:section(project|learning|blog|friend)?', component: () => import('./views/WorkspaceHomeView.vue'), meta: { workspace: true } },
    { path: '/preview/:section(project|learning|blog|friend)?', redirect: to => ({ path: to.params.section ? `/${to.params.section}` : '/', query: to.query, hash: to.hash }) },
    { path: '/courses/:id', redirect: to => ({ path: '/learning', query: { ...to.query, course: to.params.id } }) },
    { path: '/studio/:tab(progress|projects|import|friends)?', component: () => import('./views/StudioView.vue') },
    { path: '/:pathMatch(.*)*', component: NotFoundView },
  ],
  scrollBehavior(to, from, saved) {
    if (saved) return saved
    if (to.hash) return { el: to.hash, top: 100, behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' }
    if (to.path !== from.path) return { top: 0 }
  },
})

router.afterEach(async (to, from) => {
  if (from.matched.length && to.path !== from.path) {
    await nextTick()
    document.querySelector('main')?.focus({ preventScroll: true })
  }
})

// Keep the restored theme and shell until the initial route is resolved.
const app = createApp(App).use(router)
router.isReady().then(() => app.mount('#app'))
