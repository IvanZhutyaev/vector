import { createRouter, createWebHistory } from 'vue-router'
import WorkspaceView from '../views/WorkspaceView.vue'
import RegisterView from '../views/RegisterView.vue'
import LoginView from '../views/LoginView.vue'
import { workspace } from '../services/workspace'
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/welcome', redirect: '/dashboard' },
    { path: '/register', component: RegisterView },
    { path: '/login', component: LoginView },
    { path: '/:page/:id?', component: WorkspaceView },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
router.beforeEach(to => {
  const guestPages = ['/register', '/login']
  if (!workspace.registered && !guestPages.includes(to.path)) return '/login'
  if (workspace.registered && guestPages.includes(to.path)) return '/dashboard'
})
