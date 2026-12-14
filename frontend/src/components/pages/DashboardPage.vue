<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import CompanyMap from '../CompanyMap.vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { requestStatusText } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

const isDeveloper = computed(() => workspace.profile.role === 'developer')
const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
const relevantProposals = computed(() => workspace.proposals.filter(p => requests.value.some(r => r.id === p.requestId)))
const ownProposals = computed(() => workspace.proposals.filter(p => p.developerId === 'self'))
const visibleRequests = computed(() => requests.value.filter(r =>
  (!isDeveloper.value || r.status !== 'selected') &&
  !workspace.declined.includes(r.id),
))

onMounted(async () => {
  await platform.refreshMe()
  await platform.loadWorkspace()
  if (isDeveloper.value) await platform.loadExecutorData()
})
</script>

<template>
  <div class="page-wrap dashboard" :class="{ professional: isDeveloper }">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
    <p v-if="platform.isLoading" role="status">Загружаем данные с сервера…</p>
    <template v-if="!isDeveloper">
<div class="page-intro">
<div>
<span class="eyebrow">РАБОЧЕЕ ПРОСТРАНСТВО</span>
<h1>{{ workspace.profile.company || 'Обзор проектов' }}
</h1>
<p>Управляйте запросами и сравнивайте предложения специалистов.</p>
</div>
<RouterLink class="button outline" to="/management"><AppIcon name="sales" /> Аналитика</RouterLink>
<RouterLink class="button primary" :class="{ 'dashboard-primary-action': !relevantProposals.length }" to="/new-request">
<AppIcon name="plus" :size="18" /> Новый запрос</RouterLink>
</div>
      <section class="workspace-banner">
        <div>
          <span class="eyebrow">ДИАГНОСТИКА БИЗНЕСА</span>
          <h2>{{ workspace.diagnosticId ? 'Продолжите работу над запросом' : 'Что стоит автоматизировать?' }}</h2>
          <p>{{ workspace.diagnosticId ? 'Ваши ответы сохранены. Вернитесь к диагностике и проверьте черновик.' : 'Загрузите регламент или таблицу. Аудит покажет, где команда теряет время. Обсудите с копилотом, какой процесс выбрать для пилота.' }}</p>
          <div class="journey-actions">
            <RouterLink v-if="workspace.diagnosticId" class="button primary" to="/new-request">К запросу <AppIcon name="arrow" /></RouterLink>
            <RouterLink v-else class="button primary" to="/knowledge?audit=1"><AppIcon name="documents" /> Аудит документа</RouterLink>
            <RouterLink class="button outline" to="/copilot?intent=priority"><AppIcon name="copilot" /> Обсудить приоритеты</RouterLink>
          </div>
        </div>
        <img src="../../assets/prism.webp" alt="" />
      </section>
      <div class="summary-grid">
<div class="summary-card">
<AppIcon name="briefcase" />
<span>Всего запросов</span>
<strong>{{ requests.length }}</strong>
<small>Задачи вашего бизнеса</small>
</div>
<div class="summary-card">
<AppIcon name="file" />
<span>Предложения</span>
<strong>{{ relevantProposals.length }}</strong>
<small>Подходы специалистов</small>
</div>
<div class="summary-card">
<AppIcon name="clock" />
<span>Ожидают решения</span>
<strong>{{ relevantProposals.filter(p => p.status === 'pending').length }}</strong>
<small>Можно сравнить сейчас</small>
</div>
</div>
      <CompanyMap v-if="workspace.companyId" :company="workspace.companyId" />
      <div class="dashboard-grid">
<section class="surface main-surface">
<div class="section-heading">
<div>
<span class="eyebrow">ВАШИ ПРОЕКТЫ</span>
<h2>Запросы в работе</h2>
</div>
<RouterLink class="subtle-link" to="/requests">Все запросы <AppIcon name="arrow" :size="16" />
</RouterLink>
</div>
<RouterLink v-for="r in requests.slice(0, 3)" :key="r.id" class="project-row" :to="`/request/${r.id}`">
<span class="project-icon">
<AppIcon name="briefcase" />
</span>
<span class="project-row-main">
<strong>{{ r.title }}</strong>
<small>{{ r.category }} · {{ r.posted }}</small>
</span>
<span class="status" :class="r.status">{{ requestStatusText(r) }}</span>
<AppIcon name="arrow" :size="17" />
</RouterLink>
<div v-if="!requests.length" class="empty-block">
<p>Пока нет запросов. Опишите первую задачу, чтобы получить предложения.</p>
<RouterLink class="button primary" to="/new-request">Создать запрос</RouterLink>
</div>
</section>
<aside class="surface next-card">
<span class="eyebrow">СЛЕДУЮЩИЙ ШАГ</span>
<div class="next-symbol">
<AppIcon :name="relevantProposals.length ? 'file' : 'plus'" :size="27" />
</div>
<h2>{{ relevantProposals.length ? 'Сравните подходы' : 'Опишите задачу' }}</h2>
<p>{{ relevantProposals.length ? 'У вас есть предложения. Посмотрите, как специалисты планируют решить проблему и какой результат обещают.' : 'Расскажите о проблеме обычными словами. Детали можно уточнить вместе со специалистом.' }}</p>
<RouterLink class="button dark" :class="{ 'redundant-action': !relevantProposals.length }" :to="relevantProposals.length ? '/proposals' : '/new-request'">{{ relevantProposals.length ? 'Смотреть предложения' : 'Создать запрос' }} <AppIcon name="arrow" :size="17" />
</RouterLink>
</aside>
</div>
    </template>
    <template v-else>
<div class="page-intro">
<div>
<span class="eyebrow">ПРОФЕССИОНАЛЬНОЕ ПРОСТРАНСТВО</span>
<h1>Новые возможности для вас</h1>
<p>Изучайте задачи бизнеса и предлагайте решения там, где ваш опыт действительно подходит.</p>
</div>
<RouterLink class="button primary" to="/opportunities">Смотреть возможности <AppIcon name="arrow" :size="17" />
</RouterLink>
</div>
<div class="summary-grid">
<div class="summary-card">
<AppIcon name="compass" />
<span>Открытые запросы</span>
<strong>{{ workspace.requests.filter(r => r.status !== 'selected').length }}</strong>
<small>Доступны для изучения</small>
</div>
<div class="summary-card">
<AppIcon name="send" />
<span>Мои предложения</span>
<strong>{{ ownProposals.length }}</strong>
<small>Отправлены заказчикам</small>
</div>
<div class="summary-card">
<AppIcon name="bookmark" />
<span>Сохранено</span>
<strong>{{ workspace.saved.length }}</strong>
<small>Вернуться позже</small>
</div>
</div>
<div class="dashboard-grid">
<section class="surface main-surface">
<div class="section-heading">
<div>
<span class="eyebrow">АКТУАЛЬНОЕ</span>
<h2>Открытые запросы</h2>
</div>
<RouterLink class="subtle-link" to="/opportunities">Все возможности <AppIcon name="arrow" :size="16" />
</RouterLink>
</div>
<RouterLink v-for="r in visibleRequests.slice(0, 3)" :key="r.id" class="project-row" :to="`/opportunity/${r.id}`">
<span class="project-icon">
<AppIcon name="briefcase" />
</span>
<span class="project-row-main">
<strong>{{ r.title }}</strong>
<small>{{ r.company }} · {{ r.category }}</small>
</span>
<span class="row-budget">{{ r.budget }}</span>
<AppIcon name="arrow" :size="17" />
</RouterLink>
</section>
<aside class="surface next-card">
<span class="eyebrow">ВАШ ПРОФИЛЬ</span>
<div class="next-symbol">
<AppIcon name="user" :size="27" />
</div>
<h2>Расскажите о подходе</h2>
<p>Заказчики оценивают не только инструменты. Покажите, какие задачи вы решаете и как работаете с бизнесом.</p>
<RouterLink class="button dark" to="/profile">Открыть профиль <AppIcon name="arrow" :size="17" />
</RouterLink>
</aside>
</div>
    </template>
  </div>
</template>
