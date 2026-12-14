<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import ModelSettings from '../ModelSettings.vue'
import { money } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

const isAdmin = computed(() => workspace.backendRole === 'admin')

onMounted(async () => {
  await platform.refreshMe()
  await platform.loadAdmin()
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
    <div v-if="!isAdmin" class="surface empty-block">
      <h2>Доступ запрещён</h2>
      <p>Панель администратора доступна только роли admin.</p>
      <RouterLink class="button primary" to="/dashboard">Вернуться</RouterLink>
    </div>
    <template v-else>
<div class="page-intro">
<div>
<span class="eyebrow">АДМИНИСТРИРОВАНИЕ</span>
<h1>Панель платформы</h1>
<p>Пользователи, задачи, пилоты и модерация.</p>
</div>
</div>
<div v-if="platform.adminStats" class="summary-grid">
<div class="summary-card">
<span>Пользователи</span>
<strong>{{ platform.adminStats.users_total }}</strong>
<small>клиентов: {{ platform.adminStats.customers }} · исполнителей: {{ platform.adminStats.executors }}</small>
</div>
<div class="summary-card">
<span>Задачи</span>
<strong>{{ platform.adminStats.tasks_total }}</strong>
<small>опубликовано: {{ platform.adminStats.tasks_published }}</small>
</div>
<div class="summary-card">
<span>Пилоты</span>
<strong>{{ platform.adminStats.pilots_total }}</strong>
<small>принято: {{ platform.adminStats.pilots_accepted }}</small>
</div>
<div class="summary-card">
<span>События доверия</span>
<strong>{{ platform.adminStats.trust_events_total }}</strong>
<small>диагностик: {{ platform.adminStats.diagnostics_total }} · завершено: {{ platform.adminStats.diagnostics_completed }}</small>
</div>
<div class="summary-card">
<span>Выручка платформы</span>
<strong>{{ money(platform.adminStats.commission_revenue, platform.adminStats.commission_currency) }}</strong>
<small>комиссия с принятых пилотов · симуляция</small>
</div>
</div>
<div class="filter-pills">
<button :class="{ active: platform.adminTab === 'users' }" @click="platform.adminTab = 'users'">Пользователи</button>
<button :class="{ active: platform.adminTab === 'tasks' }" @click="platform.adminTab = 'tasks'">Задачи</button>
<button :class="{ active: platform.adminTab === 'pilots' }" @click="platform.adminTab = 'pilots'">Пилоты</button>
<button :class="{ active: platform.adminTab === 'ai' }" @click="platform.adminTab = 'ai'">ИИ и расходы</button>
<button :class="{ active: platform.adminTab === 'verification' }" @click="platform.adminTab = 'verification'">Верификация<template v-if="platform.adminVerifications && (platform.adminVerifications.executors.length + platform.adminVerifications.companies.length)"> ({{ platform.adminVerifications.executors.length + platform.adminVerifications.companies.length }})</template></button>
</div>
<template v-if="platform.adminTab === 'users' && platform.adminUsers">
<div class="proposal-index">
<article v-for="user in platform.adminUsers.items" :key="user.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">{{ (user.first_name || user.email).slice(0, 1).toUpperCase() }}</span>
<div>
<strong>{{ user.first_name || user.email }} {{ user.last_name || '' }}</strong>
<small>{{ user.email }} · {{ user.role }}</small>
</div>
</div>
<p>Статус: {{ user.status }}</p>
<div class="proposal-index-foot">
<span>{{ new Date(user.created_at).toLocaleDateString('ru-RU') }}</span>
<span class="proposal-actions">
<template v-if="user.role === 'executor'">
<button class="button quiet" type="button" @click="platform.moderate(user.id, 'verify')">Верифицировать</button>
<button class="button quiet" type="button" @click="platform.moderate(user.id, 'reject')">Отклонить</button>
</template>
<button v-if="user.status !== 'blocked'" class="button quiet" type="button" @click="platform.moderate(user.id, 'block')">Заблокировать</button>
<button v-else class="button quiet" type="button" @click="platform.moderate(user.id, 'unblock')">Разблокировать</button>
</span>
</div>
</article>
</div>
</template>
<template v-else-if="platform.adminTab === 'tasks' && platform.adminTasks">
<div class="proposal-index">
<article v-for="task in platform.adminTasks.items" :key="task.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">З</span>
<div>
<strong>{{ task.title }}</strong>
<small>{{ task.customer_email }} · {{ task.status }}</small>
</div>
</div>
<p>{{ task.category || '' }} {{ task.industry || '' }}</p>
<div class="proposal-index-foot">
<span>{{ task.currency }} · {{ new Date(task.created_at).toLocaleDateString('ru-RU') }}</span>
</div>
</article>
</div>
</template>
<template v-else-if="platform.adminTab === 'pilots' && platform.adminPilots">
<div class="proposal-index">
<article v-for="pilot in platform.adminPilots.items" :key="pilot.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">П</span>
<div>
<strong>{{ pilot.task_title }}</strong>
<small>{{ pilot.customer_email }} → {{ pilot.executor_email }}</small>
</div>
</div>
<p>{{ pilot.status }} · {{ pilot.agreed_amount }} {{ pilot.currency }}<template v-if="pilot.nda_required"> · NDA: {{ pilot.nda_accepted ? 'подтверждено' : 'ожидается' }}</template>
</p>
<div class="proposal-index-foot">
<span>{{ new Date(pilot.created_at).toLocaleDateString('ru-RU') }}</span>
</div>
</article>
</div>
</template>
<template v-else-if="platform.adminTab === 'ai' && platform.adminAI">
<ModelSettings />
<div class="summary-grid">
<div class="summary-card">
<span>Вызовы AI</span>
<strong>{{ platform.adminAI.stats.total_calls }}</strong>
<small>за 30 дней</small>
</div>
<div class="summary-card">
<span>Токены</span>
<strong>{{ platform.adminAI.stats.total_tokens }}</strong>
<small>суммарно</small>
</div>
<div class="summary-card">
<span>Латентность</span>
<strong>{{ Math.round(platform.adminAI.stats.total_latency_ms / 1000) }}с</strong>
<small>суммарно</small>
</div>
<div class="summary-card">
<span>Расход на AI</span>
<strong>{{ money(platform.adminAI.stats.total_cost_rub || 0, 'RUB') }}</strong>
<small>оценка по тарифам · за 30 дней</small>
</div>
</div>
<template v-if="platform.adminAI.economics">
<h3>Юнит-экономика</h3>
<div class="proposal-index">
<article class="surface proposal-index-card">
<p>Диагностика: <strong>{{ platform.adminAI.economics.cost_per_diagnostic != null ? money(platform.adminAI.economics.cost_per_diagnostic, 'RUB') : '—' }}</strong> за завершённую<template v-if="platform.adminAI.economics.diagnostics_completed"> ({{ platform.adminAI.economics.diagnostics_completed }} шт.)</template></p>
</article>
<article class="surface proposal-index-card">
<p>Задача: <strong>{{ platform.adminAI.economics.cost_per_task != null ? money(platform.adminAI.economics.cost_per_task, 'RUB') : '—' }}</strong> за опубликованную<template v-if="platform.adminAI.economics.tasks_published"> ({{ platform.adminAI.economics.tasks_published }} шт.)</template></p>
</article>
<article class="surface proposal-index-card">
<p>Пользователь AI: <strong>{{ platform.adminAI.economics.cost_per_user != null ? money(platform.adminAI.economics.cost_per_user, 'RUB') : '—' }}</strong><template v-if="platform.adminAI.economics.ai_users"> на {{ platform.adminAI.economics.ai_users }} активных</template></p>
</article>
</div>
</template>
<template v-if="platform.adminAI.stats.by_service?.length">
<h3>По типам операций</h3>
<div class="proposal-index">
<article v-for="s in platform.adminAI.stats.by_service" :key="s.service_type" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">AI</span>
<div>
<strong>{{ s.service_type }}</strong>
</div>
</div>
<p>{{ s.calls }} вызовов · {{ s.tokens }} токенов · {{ money(s.cost_rub, 'RUB') }}</p>
</article>
</div>
</template>
<template v-if="platform.adminAI.stats.by_provider?.length">
<h3>По провайдерам</h3>
<div class="proposal-index">
<article v-for="p in platform.adminAI.stats.by_provider" :key="p.provider + p.model" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">AI</span>
<div>
<strong>{{ p.provider }}<template v-if="p.model"> · {{ p.model }}</template>
</strong>
</div>
</div>
<p>{{ p.calls }} вызовов · {{ p.tokens }} токенов</p>
</article>
</div>
</template>
<template v-if="platform.adminAI.stats.daily?.length">
<h3>По дням</h3>
<div class="proposal-index">
<article v-for="d in platform.adminAI.stats.daily" :key="d.day" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">{{ d.day }}</span>
</div>
<p>{{ d.calls }} вызовов · {{ d.tokens }} токенов</p>
</article>
</div>
</template>
<h3>Последние вызовы</h3>
<div class="proposal-index">
<article v-for="log in platform.adminAI.logs" :key="log.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">AI</span>
<div>
<strong>{{ log.service_type || 'llm' }} · {{ log.provider }}<template v-if="log.model"> · {{ log.model }}</template>
</strong>
<small>{{ new Date(log.created_at).toLocaleString('ru-RU') }}</small>
</div>
</div>
<p>{{ log.calls }} вызовов · {{ log.total_tokens }} токенов · {{ log.latency_ms }} мс<template v-if="log.estimated_cost != null"> · {{ money(log.estimated_cost, 'RUB') }}</template></p>
</article>
</div>
</template>
<template v-else-if="platform.adminTab === 'verification' && platform.adminVerifications">
<h3>Исполнители на верификации</h3>
<div v-if="!platform.adminVerifications.executors.length" class="surface empty-block"><p>Нет заявок.</p></div>
<div v-else class="proposal-index">
<article v-for="item in platform.adminVerifications.executors" :key="item.user_id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">{{ (item.name || item.email).slice(0, 1).toUpperCase() }}</span>
<div>
<strong>{{ item.name || item.email }}</strong>
<small>{{ item.email }}<template v-if="item.legal_form"> · {{ item.legal_form }}</template></small>
</div>
</div>
<p>
<template v-if="item.inn">ИНН: {{ item.inn }} · </template>
<template v-if="item.portfolio_url"><a :href="item.portfolio_url" target="_blank" rel="noopener">портфолио</a> · </template>
подана: {{ new Date(item.submitted_at).toLocaleDateString('ru-RU') }}
</p>
<div class="proposal-index-foot">
<span class="proposal-actions">
<button class="button quiet" type="button" @click="platform.moderate(item.user_id, 'verify')">Подтвердить</button>
<button class="button quiet" type="button" @click="platform.moderate(item.user_id, 'reject')">Отклонить</button>
</span>
</div>
</article>
</div>
<h3>Компании на верификации</h3>
<div v-if="!platform.adminVerifications.companies.length" class="surface empty-block"><p>Нет заявок.</p></div>
<div v-else class="proposal-index">
<article v-for="company in platform.adminVerifications.companies" :key="company.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">{{ company.name.slice(0, 1).toUpperCase() }}</span>
<div>
<strong>{{ company.name }}</strong>
<small>{{ company.owner_email }}</small>
</div>
</div>
<p><template v-if="company.inn">ИНН: {{ company.inn }} · </template>подана: {{ new Date(company.created_at).toLocaleDateString('ru-RU') }}</p>
<div class="proposal-index-foot">
<span class="proposal-actions">
<button class="button quiet" type="button" @click="platform.moderateCompany(company.id, 'verify')">Подтвердить</button>
<button class="button quiet" type="button" @click="platform.moderateCompany(company.id, 'reject')">Отклонить</button>
</span>
</div>
</article>
</div>
</template>
    </template>
  </div>
</template>
