<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import AppIcon from './components/AppIcon.vue'
import { useWorkspaceStore } from './stores/workspace'
import { platformApi, hasAuthTokens, type ApiNotification } from './services/api'
const workspace = useWorkspaceStore()
const offline = import.meta.env.VITE_OFFLINE_STAND === '1'
const route = useRoute()
const router = useRouter()
const mobileOpen = ref(false)
const isRegistration = computed(() => ['/register', '/login', '/demo', '/demo/finance'].includes(route.path))
const customerNav = [{ label: 'Обзор', to: '/dashboard', icon: 'grid' }, { label: 'Аналитика', to: '/management', icon: 'sales' }, { label: 'Финансы', to: '/finance', icon: 'ruble' }, { label: 'Копилот', to: '/copilot', icon: 'copilot' }, { label: 'Мои запросы', to: '/requests', icon: 'briefcase' }, { label: 'Предложения', to: '/proposals', icon: 'file' }, { label: 'Специалисты', to: '/specialists', icon: 'users' }, { label: 'Диагностика', to: '/diagnostics', icon: 'spark' }, { label: 'База знаний', to: '/knowledge', icon: 'documents' }]
const developerNav = [{ label: 'Обзор', to: '/dashboard', icon: 'grid' }, { label: 'Возможности', to: '/opportunities', icon: 'compass' }, { label: 'Мои предложения', to: '/my-proposals', icon: 'send' }, { label: 'Сохранённое', to: '/saved', icon: 'bookmark' }]
const adminNav = [{ label: 'Администрирование', to: '/admin', icon: 'sliders' }]
const nav = computed(() => {
  const base = workspace.profile.role === 'developer' ? developerNav : customerNav
  return workspace.backendRole === 'admin' ? [...base, ...adminNav] : base
})
const notifications = ref<ApiNotification[]>([])
const notifOpen = ref(false)
const unreadCount = computed(() => notifications.value.filter(n => !n.is_read).length)
async function loadNotifications() {
  // Не дёргаем API без сессии и на страницах входа/регистрации — иначе 401 в консоли.
  if (isRegistration.value || !hasAuthTokens()) { notifications.value = []; return }
  try { notifications.value = await platformApi.listNotifications() } catch { /* ignore */ }
}
async function openNotification(n: ApiNotification) {
  if (!n.is_read) {
    try { await platformApi.markNotificationRead(n.id); n.is_read = true } catch { /* ignore */ }
  }
  notifOpen.value = false
  // Внутренние ссылки ведём через router — иначе каждый клик по
  // уведомлению перезагружает всё SPA и сбрасывает вкладку.
  if (n.link?.startsWith('/')) void router.push(n.link)
  else if (n.link) window.location.href = n.link
}
async function markAllRead() {
  try { await platformApi.markAllNotificationsRead(); notifications.value.forEach(n => { n.is_read = true }) } catch { /* ignore */ }
}
const title = computed(() => ({ dashboard: 'Обзор', requests: 'Мои запросы', proposals: 'Предложения', specialists: 'Специалисты', opportunities: 'Возможности', 'my-proposals': 'Мои предложения', saved: 'Сохранённое', profile: 'Профиль', 'new-request': 'Новый запрос', request: 'Запрос', opportunity: 'Возможность', compare: 'Сравнение предложений', specialist: 'Профиль специалиста', diagnostics: 'Диагностика', knowledge: 'База знаний', management: 'Аналитика', finance: 'Финансы', copilot: 'Копилот', admin: 'Администрирование' } as Record<string,string>)[String(route.name)] || 'Рабочее пространство')
onMounted(() => {
  window.addEventListener('resize', closeWideMenu)
  void loadNotifications()
  notifTimer = window.setInterval(loadNotifications, 30000)
})
watch(() => route.fullPath, () => { mobileOpen.value = false })
function closeWideMenu() { if (window.innerWidth > 900) mobileOpen.value = false }
let notifTimer: number | undefined
onUnmounted(() => { window.removeEventListener('resize', closeWideMenu); if (notifTimer) window.clearInterval(notifTimer) })
</script>
<template>
  <div v-if="isRegistration" class="registration-shell"><RouterView /></div>
  <div v-else class="app-shell">
    <aside class="sidebar" :class="{ open: mobileOpen }">
      <div class="sidebar-top"><RouterLink class="wordmark" to="/dashboard">вектор<span class="wordmark-period">.</span></RouterLink><button class="mobile-close icon-button" type="button" aria-label="Закрыть меню" @click="mobileOpen = false"><AppIcon name="close" /></button></div>
      <div class="workspace-label">НАВИГАЦИЯ</div>
      <nav class="side-nav" aria-label="Основная навигация"><RouterLink v-for="item in nav" :key="item.to" :to="item.to"><AppIcon :name="item.icon" :size="19" /><span>{{ item.label }}</span></RouterLink></nav>
      <div class="sidebar-bottom"><RouterLink to="/profile" class="account-card"><span class="account-avatar">{{ (workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name).slice(0, 1).toUpperCase() }}</span><span class="account-copy"><strong>{{ workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name }}</strong><small :title="workspace.profile.email">{{ workspace.profile.email || 'Профиль' }}</small></span><AppIcon name="arrow" :size="16" /></RouterLink><button class="icon-button sidebar-logout" type="button" aria-label="Выйти из аккаунта" title="Выйти" @click="workspace.logout()"><AppIcon name="logout" :size="18" /></button></div>
    </aside>
    <button v-if="mobileOpen" class="scrim" type="button" aria-label="Закрыть меню" @click="mobileOpen = false"></button>
    <div class="main-frame"><header class="topbar"><div class="topbar-start"><button class="mobile-menu icon-button" type="button" :aria-expanded="mobileOpen" aria-label="Открыть меню" @click="mobileOpen = true"><AppIcon name="menu" /></button><div class="topbar-breadcrumb"><span>{{ workspace.profile.role === 'customer' ? 'Бизнес' : 'Разработчик' }}</span><span class="crumb-sep">/</span><strong>{{ title }}</strong></div></div><div class="topbar-end"><RouterLink to="/demo" class="demo-link"><AppIcon name="spark" :size="16" /> Демо</RouterLink><div class="notif-wrap"><button class="icon-button notif-bell" type="button" aria-label="Уведомления" @click="notifOpen = !notifOpen"><AppIcon name="bell" :size="19" /><span v-if="unreadCount" class="notif-badge">{{ unreadCount }}</span></button><div v-if="notifOpen" class="notif-panel surface"><div class="notif-head"><strong>Уведомления</strong><button v-if="unreadCount" class="button quiet" type="button" @click="markAllRead">Прочитать все</button></div><div v-if="!notifications.length" class="empty-block"><p>Пока пусто</p></div><button v-for="n in notifications" :key="n.id" class="notif-item" :class="{ unread: !n.is_read }" type="button" @click="openNotification(n)"><strong>{{ n.title }}</strong><p v-if="n.message">{{ n.message }}</p><small>{{ new Date(n.created_at).toLocaleString('ru-RU') }}</small></button></div></div><RouterLink to="/profile" class="topbar-avatar" aria-label="Открыть профиль">{{ (workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name).slice(0, 1).toUpperCase() }}</RouterLink></div></header><main>
      <p v-if="offline" class="offline-notice" role="status">Изолированный стенд · Ответы GigaChat имитируются. Используйте только тестовые данные.</p>
      <p v-else-if="workspace.profile.email.endsWith('@demo.invalid')" class="offline-notice">«Север» · Демонстрационные данные. Используйте только вымышленные документы.</p>
      <RouterView v-slot="{ Component }">
        <Transition name="section-in"><component :is="Component" /></Transition>
      </RouterView>
    </main></div>
    <div v-if="workspace.toast" class="toast" role="status"><AppIcon name="check" :size="18" />{{ workspace.toast }}</div>
  </div>
</template>
