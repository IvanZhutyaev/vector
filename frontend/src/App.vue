<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import AppIcon from './components/AppIcon.vue'
import { workspace } from './services/workspace'
const route = useRoute()
const mobileOpen = ref(false)
const isRegistration = computed(() => route.path === '/register')
const customerNav = [{ label: 'Обзор', to: '/dashboard', icon: 'grid' }, { label: 'Мои запросы', to: '/requests', icon: 'briefcase' }, { label: 'Предложения', to: '/proposals', icon: 'file' }, { label: 'Специалисты', to: '/specialists', icon: 'users' }, { label: 'Диагностика', to: '/diagnostics', icon: 'spark' }]
const developerNav = [{ label: 'Обзор', to: '/dashboard', icon: 'grid' }, { label: 'Возможности', to: '/opportunities', icon: 'compass' }, { label: 'Мои предложения', to: '/my-proposals', icon: 'send' }, { label: 'Сохранённое', to: '/saved', icon: 'bookmark' }]
const adminNav = [{ label: 'Администрирование', to: '/admin', icon: 'sliders' }]
const nav = computed(() => {
  const base = workspace.profile.role === 'developer' ? developerNav : customerNav
  return workspace.backendRole === 'admin' ? [...base, ...adminNav] : base
})
const title = computed(() => ({ dashboard: 'Обзор', requests: 'Мои запросы', proposals: 'Предложения', specialists: 'Специалисты', opportunities: 'Возможности', 'my-proposals': 'Мои предложения', saved: 'Сохранённое', profile: 'Профиль', 'new-request': 'Новый запрос', request: 'Запрос', opportunity: 'Возможность', compare: 'Сравнение предложений', specialist: 'Профиль специалиста', diagnostics: 'Диагностика', admin: 'Администрирование' } as Record<string,string>)[String(route.params.page)] || 'Рабочее пространство')
watch(() => route.fullPath, () => { mobileOpen.value = false })
function closeWideMenu() { if (window.innerWidth > 900) mobileOpen.value = false }
onMounted(() => window.addEventListener('resize', closeWideMenu))
onUnmounted(() => window.removeEventListener('resize', closeWideMenu))
</script>
<template>
  <div v-if="isRegistration" class="registration-shell"><RouterView /></div>
  <div v-else class="app-shell">
    <aside class="sidebar" :class="{ open: mobileOpen }">
      <div class="sidebar-top"><RouterLink class="wordmark" to="/dashboard">вектор<span class="wordmark-period">.</span></RouterLink><button class="mobile-close icon-button" type="button" aria-label="Закрыть меню" @click="mobileOpen = false"><AppIcon name="close" /></button></div>
      <div class="workspace-label">НАВИГАЦИЯ</div>
      <nav class="side-nav" aria-label="Основная навигация"><RouterLink v-for="item in nav" :key="item.to" :to="item.to"><AppIcon :name="item.icon" :size="19" /><span>{{ item.label }}</span></RouterLink></nav>
      <div class="sidebar-bottom"><RouterLink to="/profile" class="account-card"><span class="account-avatar">{{ (workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name).slice(0, 1).toUpperCase() }}</span><span class="account-copy"><strong>{{ workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name }}</strong><small>Профиль</small></span><AppIcon name="arrow" :size="16" /></RouterLink></div>
    </aside>
    <button v-if="mobileOpen" class="scrim" type="button" aria-label="Закрыть меню" @click="mobileOpen = false"></button>
    <div class="main-frame"><header class="topbar"><div class="topbar-start"><button class="mobile-menu icon-button" type="button" :aria-expanded="mobileOpen" aria-label="Открыть меню" @click="mobileOpen = true"><AppIcon name="menu" /></button><div class="topbar-breadcrumb"><span>{{ workspace.profile.role === 'customer' ? 'Бизнес' : 'Разработчик' }}</span><span class="crumb-sep">/</span><strong>{{ title }}</strong></div></div><div class="topbar-end"><RouterLink to="/profile" class="topbar-avatar" aria-label="Открыть профиль">{{ (workspace.profile.role === 'customer' ? workspace.profile.company : workspace.profile.name).slice(0, 1).toUpperCase() }}</RouterLink></div></header><main><RouterView /></main></div>
    <div v-if="workspace.toast" class="toast" role="status"><AppIcon name="check" :size="18" />{{ workspace.toast }}</div>
  </div>
</template>
