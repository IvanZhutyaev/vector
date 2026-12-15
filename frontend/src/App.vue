<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import AppIcon from './components/AppIcon.vue'
import QuickNavigation from './components/QuickNavigation.vue'
import { useWorkspaceStore } from './stores/workspace'
import { platformApi, hasAuthTokens, type ApiNotification } from './services/api'
import { sections } from './services/navigation'

const workspace = useWorkspaceStore()
const offline = import.meta.env.VITE_OFFLINE_STAND === '1'
const route = useRoute()
const router = useRouter()
const publicPage = computed(() => ['/register','/login','/demo','/demo/finance'].includes(route.path))
const developer = computed(() => workspace.profile.role === 'developer')
const account = computed(() => (developer.value ? workspace.profile.name : workspace.profile.company) || workspace.profile.name || 'Профиль')
const nav = computed(() => sections(developer.value,workspace.backendRole === 'admin'))
const titles:Record<string,string> = {
  profile:'Профиль', 'new-request':'Новый запрос', request:'Запрос', opportunity:'Возможность',
  compare:'Сравнение предложений', specialist:'Профиль специалиста', 'demo-finance':'Финансы «Севера»',
  '/login':'Вход', '/register':'Регистрация', '/demo':'Карта бизнеса', '#process':'Схема процесса',
  '#estimate':'Расчёт и ТЗ', '#pilot':'Пилот',
}
const title = computed(() => nav.value.find(n=>n.to===route.path)?.label ?? titles[String(route.name)]
  ?? (route.path==='/demo' ? titles[route.hash] : undefined) ?? titles[route.path] ?? 'Рабочее пространство')
const parent = computed(() => {
  const links:Record<string,string> = { request:'/requests', compare:'/requests', opportunity:'/opportunities', specialist:'/specialists', 'new-request':'/requests' }
  return nav.value.find(n=>n.to===links[String(route.name)])
})
const narrow = window.matchMedia('(max-width: 900px)')
const mobile = ref(narrow.matches)
const compact = ref(sessionStorage.getItem('vector.compact')==='1')
watch(compact, v => sessionStorage.setItem('vector.compact',v?'1':'0'))
const sidebar = ref<HTMLElement>()
const panel = ref<HTMLDialogElement>()
const main = ref<HTMLElement>()
function menu() { return sidebar.value instanceof HTMLDialogElement ? sidebar.value : null }
function resize() { menu()?.close(); mobile.value=narrow.matches }
function closePanels() { menu()?.close(); panel.value?.close() }

const notifications = ref<ApiNotification[]>([])
const unread = computed(() => notifications.value.filter(n => !n.is_read).length)
const noticeError = ref('')
const loading = ref(false)
let sequence=0
async function loadNotifications() {
  const seq=++sequence
  if (publicPage.value || !hasAuthTokens()) { notifications.value=[]; loading.value=false; return }
  loading.value=true
  try {
    const data=await platformApi.listNotifications()
    if (seq!==sequence) return
    notifications.value=data
    noticeError.value=''
  } catch {
    if (seq===sequence) noticeError.value='Не удалось обновить уведомления.'
  } finally { if (seq===sequence) loading.value=false }
}
async function openNotification(n:ApiNotification) {
  if (!n.is_read) {
    try { await platformApi.markNotificationRead(n.id); n.is_read=true }
    catch { noticeError.value='Не удалось отметить уведомление прочитанным.' }
  }
  if (n.link?.startsWith('/') && !n.link.startsWith('//')) {
    closePanels()
    void router.push(n.link)
  }
}
async function markAllRead() {
  try {
    await platformApi.markAllNotificationsRead()
    notifications.value.forEach(n=>{n.is_read=true})
  } catch { noticeError.value='Не удалось отметить уведомления прочитанными.' }
}

const navigating = ref(false)
const failedRoute = ref('')
let delay: number | undefined
const removeBefore=router.beforeEach(() => {
  failedRoute.value=''
  clearTimeout(delay)
  delay=window.setTimeout(()=>{navigating.value=true},180)
})
function finish() { clearTimeout(delay); navigating.value=false }
const removeAfter=router.afterEach(finish)
const removeError=router.onError((_e,to) => { finish(); failedRoute.value=to.fullPath })
watch(title,t=>{document.title=t+' · Вектор'}, {immediate:true})
watch(() => route.fullPath, async () => {
  closePanels()
  await nextTick()
  main.value?.focus({preventScroll:true})
})
watch(publicPage, loadNotifications)
let timer: number | undefined
onMounted(() => {
  narrow.addEventListener('change',resize)
  void loadNotifications()
  timer=window.setInterval(loadNotifications,30000)
})
onUnmounted(() => {
  narrow.removeEventListener('change',resize)
  clearInterval(timer)
  finish(); removeBefore(); removeAfter(); removeError()
})
</script>
<template>
  <div v-if="navigating" class="route-progress" role="status"><span class="sr-only">Открываем раздел…</span></div>
  <div v-if="failedRoute" class="route-failure" role="alert">
    Не удалось загрузить раздел. Проверьте соединение.
    <a class="button quiet" :href="failedRoute">Повторить загрузку</a>
  </div>
  <div v-if="publicPage" class="registration-shell"><RouterView /></div>
  <div v-else class="app-shell" :class="{ compact: compact && !mobile }">
    <a class="skip-main" href="#content" @click.prevent="main?.focus()">К содержимому</a>
    <component :is="mobile ? 'dialog' : 'aside'" id="navigation" ref="sidebar" class="sidebar" aria-label="Меню кабинета" @click.self="mobile && menu()?.close()">
      <div class="sidebar-top">
        <RouterLink class="wordmark" to="/dashboard" aria-label="Вектор · Обзор" @click="closePanels"><span>вектор<span class="wordmark-period">.</span></span></RouterLink>
        <button v-if="mobile" class="icon-button" autofocus aria-label="Закрыть меню" @click="closePanels"><AppIcon name="close"/></button>
      </div>
      <nav class="side-nav" aria-label="Основная навигация">
        <template v-for="(item,i) in nav" :key="item.to">
          <div v-if="item.group!==nav[i-1]?.group" class="workspace-label">{{ item.group }}</div>
          <RouterLink :to="item.to" :title="item.label" :aria-label="item.label" :class="{ related: parent?.to===item.to }" @click="closePanels">
            <AppIcon :name="item.icon"/><span>{{ item.label }}</span>
          </RouterLink>
        </template>
      </nav>
      <div class="sidebar-bottom">
        <RouterLink to="/profile" class="account-card" :title="account" :aria-label="'Профиль · '+account" @click="closePanels">
          <span class="account-avatar">{{ account[0]?.toUpperCase() }}</span>
          <span class="account-copy"><strong>{{ account }}</strong><small>{{ developer?'Исполнитель':'Заказчик' }}</small></span>
        </RouterLink>
        <button class="icon-button sidebar-logout" aria-label="Выйти из аккаунта" title="Выйти" @click="workspace.logout()"><AppIcon name="logout" :size="18"/></button>
      </div>
    </component>
    <div class="main-frame">
      <header class="topbar">
        <div class="topbar-start">
          <button v-if="mobile" class="icon-button" aria-label="Открыть меню" aria-haspopup="dialog" aria-controls="navigation" @click="menu()?.showModal()"><AppIcon name="menu"/></button>
          <button v-else class="icon-button" :aria-label="compact?'Развернуть меню':'Свернуть меню'" :aria-expanded="!compact" aria-controls="navigation" @click="compact=!compact"><AppIcon name="panel"/></button>
          <div class="topbar-breadcrumb">
            <RouterLink v-if="parent" :to="parent.to">{{ parent.label }}</RouterLink>
            <span v-else>{{ developer ? 'Исполнитель' : 'Бизнес' }}</span>
            <span class="crumb-sep">/</span><strong>{{ title }}</strong>
          </div>
        </div>
        <div class="topbar-end">
          <QuickNavigation :links="nav" :developer="developer"/>
          <RouterLink to="/demo" class="demo-link"><AppIcon name="present" :size="17"/> Демо</RouterLink>
          <button class="icon-button notif-bell" aria-label="Уведомления" aria-haspopup="dialog" @click="panel?.showModal();loadNotifications()">
            <AppIcon name="bell"/><span v-if="unread" class="notif-badge">{{ unread }}</span>
          </button>
          <dialog ref="panel" class="notif-panel" aria-label="Уведомления" @click.self="closePanels">
            <div class="notif-content">
              <div class="notif-head">
                <strong>Уведомления</strong>
                <button v-if="unread" class="text-button" :disabled="loading" @click="markAllRead">Прочитать все</button>
                <button class="icon-button" aria-label="Закрыть уведомления" autofocus @click="closePanels"><AppIcon name="close"/></button>
              </div>
              <p v-if="noticeError" role="alert">{{ noticeError }} <button class="text-button" @click="loadNotifications">Повторить</button></p>
              <p v-else-if="loading && !notifications.length" role="status">Обновляем уведомления…</p>
              <div v-else-if="!notifications.length" class="empty-block"><AppIcon name="bell"/><p>Пока нет уведомлений</p></div>
              <button v-for="n in notifications" :key="n.id" class="notif-item" :class="{unread:!n.is_read}" @click="openNotification(n)">
                <span v-if="!n.is_read" class="sr-only">Не прочитано. </span>
                <strong>{{ n.title }}</strong><p v-if="n.message">{{ n.message }}</p><small>{{ new Date(n.created_at).toLocaleString('ru-RU') }}</small>
              </button>
            </div>
          </dialog>
        </div>
      </header>
      <main id="content" ref="main" tabindex="-1" :aria-label="title">
        <p v-if="offline" class="offline-notice" role="status">Изолированный стенд · Ответы GigaChat имитируются. Используйте только тестовые данные.</p>
        <p v-else-if="workspace.profile.email.endsWith('@demo.invalid')" class="offline-notice">«Север» · Демонстрационные данные. Используйте только вымышленные документы.</p>
        <RouterView v-slot="{ Component }">
          <Transition name="section-in"><component :is="Component"/></Transition>
        </RouterView>
      </main>
    </div>
    <div v-if="workspace.toast" class="toast" role="status"><AppIcon name="check" :size="18"/>{{ workspace.toast }}</div>
  </div>
</template>
