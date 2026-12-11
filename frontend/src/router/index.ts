import { createRouter, createWebHistory } from 'vue-router'
import WorkspaceView from '../views/WorkspaceView.vue'
import RegisterView from '../views/RegisterView.vue'
import { workspace } from '../services/workspace'
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/welcome', redirect: '/dashboard' },
    { path: '/register', component: RegisterView },
    { path: '/:page/:id?', component: WorkspaceView },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
router.beforeEach(to => {
  if (!workspace.registered && to.path !== '/register') return '/register'
  if (workspace.registered && to.path === '/register') return '/dashboard'
})
