import { createRouter, createWebHistory } from 'vue-router'
import DashboardPage from '../components/pages/DashboardPage.vue'
import RequestsPage from '../components/pages/RequestsPage.vue'
import NewRequestPage from '../components/pages/NewRequestPage.vue'
import TaskDetailPage from '../components/pages/TaskDetailPage.vue'
import ProposalsPage from '../components/pages/ProposalsPage.vue'
import ComparePage from '../components/pages/ComparePage.vue'
import SpecialistsPage from '../components/pages/SpecialistsPage.vue'
import SpecialistProfilePage from '../components/pages/SpecialistProfilePage.vue'
import DiagnosticsPage from '../components/pages/DiagnosticsPage.vue'
import ProfilePage from '../components/pages/ProfilePage.vue'
import AdminPage from '../components/pages/AdminPage.vue'
import RegisterView from '../views/RegisterView.vue'
import LoginView from '../views/LoginView.vue'
import { useWorkspaceStore } from '../stores/workspace'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: () => useWorkspaceStore().registered ? '/dashboard' : '/demo' },
    { path: '/demo', component: () => import('../views/DemoView.vue') },
    { path: '/welcome', redirect: '/dashboard' },
    { path: '/register', component: RegisterView },
    { path: '/login', component: LoginView },
    { path: '/dashboard', name: 'dashboard', component: DashboardPage },
    { path: '/requests', name: 'requests', component: RequestsPage },
    { path: '/opportunities', name: 'opportunities', component: RequestsPage },
    { path: '/saved', name: 'saved', component: RequestsPage },
    { path: '/new-request', name: 'new-request', component: NewRequestPage },
    { path: '/request/:id', name: 'request', component: TaskDetailPage },
    { path: '/opportunity/:id', name: 'opportunity', component: TaskDetailPage },
    { path: '/proposals', name: 'proposals', component: ProposalsPage },
    { path: '/my-proposals', name: 'my-proposals', component: ProposalsPage },
    { path: '/compare/:id', name: 'compare', component: ComparePage },
    { path: '/specialists', name: 'specialists', component: SpecialistsPage },
    { path: '/specialist/:id', name: 'specialist', component: SpecialistProfilePage },
    { path: '/copilot', name: 'copilot', component: () => import('../views/CopilotView.vue') },
    { path: '/finance', name: 'finance', component: () => import('../views/FinanceView.vue') },
    { path: '/demo/finance', name: 'demo-finance', component: () => import('../views/FinanceView.vue') },
    { path: '/management', name: 'management', component: () => import('../views/ManagementView.vue') },
    { path: '/knowledge', name: 'knowledge', component: () => import('../views/KnowledgeView.vue') },
    { path: '/diagnostics', name: 'diagnostics', component: DiagnosticsPage },
    { path: '/team', name: 'team', component: () => import('../views/TeamView.vue') },
    { path: '/profile', name: 'profile', component: ProfilePage },
    { path: '/admin', name: 'admin', component: AdminPage },
    { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
router.beforeEach(to => {
  const workspace = useWorkspaceStore()
  if (to.path === '/demo' || to.path === '/demo/finance') return
  if (['/management', '/finance', '/knowledge', '/copilot'].includes(to.path) && workspace.profile.role === 'developer') return '/dashboard'
  const guestPages = ['/register', '/login']
  if (!workspace.registered && !guestPages.includes(to.path)) return '/login'
  if (workspace.registered && guestPages.includes(to.path)) return '/dashboard'
})
