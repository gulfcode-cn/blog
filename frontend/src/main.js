import { createApp, nextTick } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import HomeView from './views/HomeView.vue'
import CourseView from './views/CourseView.vue'
import NotFoundView from './views/NotFoundView.vue'
import './style.css'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/preview/:section(project|learning|blog|friend)?', component: () => import('./views/WorkspaceHomeView.vue'), meta: { workspace: true } },
    { path: '/', component: HomeView },
    { path: '/courses/:id', component: CourseView },
    { path: '/studio/:tab(progress|projects|import)?', component: () => import('./views/StudioView.vue') },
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
