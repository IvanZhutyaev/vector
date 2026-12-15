<script setup lang="ts">
import { usePageLoad } from '../../stores/usePageLoad'
import LoadingState from '../LoadingState.vue'
import { nextTick, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../AppIcon.vue'
import { usePlatformStore } from '../../stores/platform'
import { diagnosticStatusText, diagnosticTitle } from '../../utils/labels'

const route = useRoute()
const detail = ref<HTMLElement>()
const platform = usePlatformStore()

const {pending,reload}=usePageLoad(async () => {
  platform.error=''
  await platform.loadDiagnostics()
  const requested = route.query.report
  if (typeof requested === 'string' && /^[a-f0-9-]{36}$/i.test(requested)) {
    platform.diagnosticDetail = null
    await platform.openDiagnostic(requested)
    await nextTick()
    detail.value?.scrollIntoView()
  }
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
      <button class="button outline" @click="reload">Повторить загрузку</button>
    </div>
<div class="page-intro">
<div>
<span class="eyebrow">ИСТОРИЯ</span>
<h1>Диагностики</h1>
<p>Все сессии AI-диагностики вашего аккаунта.</p>
</div>
<RouterLink class="button primary" to="/new-request">
<AppIcon name="plus" :size="18" /> Новая диагностика</RouterLink>
</div>
<LoadingState v-if="pending" label="Загружаем историю…"/>
<template v-else-if="!platform.error">
<div class="proposal-index">
<article v-for="item in platform.diagnosticsList" :key="item.id" class="surface proposal-index-card">
<div class="proposal-person">
<span class="person-avatar sage">Д</span>
<div>
<strong>{{ diagnosticTitle(item) }}</strong>
<small>{{ item.created_at ? new Date(item.created_at).toLocaleDateString('ru-RU') : '' }}<template v-if="item.status === 'COMPLETED' && item.result_data?.demo"> · демо-режим</template>
</small>
</div>
</div>
<p>Статус: {{ diagnosticStatusText(item.status) }}</p>
<div class="proposal-index-foot">
<span>{{ item.created_at ? new Date(item.created_at).toLocaleDateString('ru-RU') : '' }}</span>
<span class="proposal-actions">
<button class="button quiet" type="button" @click="platform.openDiagnostic(item.id)">Открыть</button>
<button v-if="item.status === 'IN_PROGRESS'" class="button primary" type="button" @click="platform.resumeDiagnostic(item)">Продолжить</button>
</span>
</div>
</article>
</div>
<div v-if="!platform.diagnosticsList.length" class="surface empty-block">
<h2>Диагностик пока нет</h2>
<p>Начните новую диагностику, чтобы сформировать запрос.</p>
<RouterLink class="button primary" to="/new-request">Новая диагностика</RouterLink>
</div>
<section ref="detail" v-if="platform.diagnosticDetail" class="surface content-section">
<div class="section-heading">
<div>
<span class="eyebrow">ДИАГНОСТИКА</span>
<h2>{{ diagnosticTitle(platform.diagnosticDetail.diagnostic) }}</h2>
</div>
<button class="icon-button" type="button" aria-label="Закрыть" @click="platform.diagnosticDetail = null">
<AppIcon name="close" :size="17" />
</button>
</div>
<section v-if="platform.diagnosticDetail.diagnostic.result_data" class="diagnostic-brief">
  <h3>{{ platform.diagnosticDetail.diagnostic.result_data.proposed_solution }}</h3>
  <ol><li v-for="action in platform.diagnosticDetail.diagnostic.result_data.next_actions" :key="action">{{ action }}</li></ol>
  <RouterLink v-if="platform.diagnosticDetail.diagnostic.status === 'COMPLETED'" class="button quiet" :to="{path:'/copilot',query:{report:platform.diagnosticDetail.diagnostic.id}}"><AppIcon name="copilot" /> Спросить копилота</RouterLink>
  <button type="button" class="button primary" @click="platform.resumeDiagnostic(platform.diagnosticDetail.diagnostic)">Открыть черновик</button>
</section>
<div v-for="message in platform.diagnosticDetail.messages" :key="message.id" class="content-block">
<span>{{ message.sender_type === 'user' ? 'ВЫ' : 'VECTOR' }}</span>
<p>{{ message.content }}</p>
</div>
</section>
</template>
  </div>
</template>
