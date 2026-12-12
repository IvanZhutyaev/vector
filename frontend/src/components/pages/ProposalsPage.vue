<script setup lang="ts">
import { computed, onMounted } from 'vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

const isDeveloper = computed(() => workspace.profile.role === 'developer')
const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
const relevantProposals = computed(() => workspace.proposals.filter(p => requests.value.some(r => r.id === p.requestId)))
const ownProposals = computed(() => workspace.proposals.filter(p => p.developerId === 'self'))
const shown = computed(() => (isDeveloper.value ? ownProposals.value : relevantProposals.value))

onMounted(async () => {
  await platform.refreshMe()
  await platform.loadWorkspace()
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
    <p v-if="platform.isLoading" role="status">Загружаем данные с сервера…</p>
<div class="page-intro">
<div>
<span class="eyebrow">{{ isDeveloper ? 'ВАШИ ОТКЛИКИ' : 'ВЫБОР РЕШЕНИЯ' }}</span>
<h1>{{ isDeveloper ? 'Мои предложения' : 'Предложения' }}</h1>
<p>{{ isDeveloper ? 'Следите за предложениями, которые отправили заказчикам.' : 'Изучите подходы специалистов и выберите подходящее решение.' }}</p>
</div>
</div>
<div class="proposal-index">
<article v-for="p in shown" :key="p.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar" :class="workspace.developerFor(p.developerId).color">{{ workspace.developerFor(p.developerId).initials }}</span>
<div>
<strong>{{ isDeveloper ? workspace.requests.find(r => r.id === p.requestId)?.company : workspace.developerFor(p.developerId).name }}</strong>
<small>{{ isDeveloper ? workspace.requests.find(r => r.id === p.requestId)?.title : workspace.developerFor(p.developerId).title }}</small>
</div>
</div>
<h2>{{ workspace.requests.find(r => r.id === p.requestId)?.title }}</h2>
<p>{{ p.approach }}</p>
<div class="proposal-index-foot">
<span>{{ p.duration }} · {{ p.price }}</span>
<RouterLink class="subtle-link" :to="`/${isDeveloper ? 'opportunity' : 'request'}/${p.requestId}`">Открыть запрос <AppIcon name="arrow" :size="16" />
</RouterLink>
</div>
</article>
</div>
<div v-if="!shown.length" class="surface empty-block">
<h2>Пока нет предложений</h2>
<p>{{ isDeveloper ? 'Изучите доступные запросы и отправьте первый отклик.' : 'Предложения появятся, когда специалисты откликнутся на ваши запросы.' }}</p>
<RouterLink class="button primary" :to="isDeveloper ? '/opportunities' : '/requests'">{{ isDeveloper ? 'Смотреть возможности' : 'Мои запросы' }}</RouterLink>
</div>
  </div>
</template>
