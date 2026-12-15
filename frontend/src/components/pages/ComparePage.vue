<script setup lang="ts">
import LoadingState from '../LoadingState.vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import OfferSummary from '../OfferSummary.vue'
import { orderOffers } from '../../services/implementation'
import MatchEvidence from '../MatchEvidence.vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore, type Proposal } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()
const route = useRoute()

const taskId = computed(() => String(route.params.id || ''))
const isDeveloper = computed(() => workspace.profile.role === 'developer')
const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
const currentRequest = computed(() => requests.value.find(r => r.id === taskId.value))
const requestProposals = computed(() => workspace.proposals.filter(p => p.requestId === currentRequest.value?.id))
const compareIds = ref<string[]>([])
const sort = ref('price')
const sorted = computed(() => orderOffers(compareProposals.value.length ? compareProposals.value : requestProposals.value,sort.value))
const compareProposals = computed(() => requestProposals.value.filter(p => compareIds.value.includes(p.id)))

function toggleCompare(pid: string) {
  compareIds.value = compareIds.value.includes(pid)
    ? compareIds.value.filter(value => value !== pid)
    : [...compareIds.value, pid].slice(-3)
}
function selectProposal(proposal: Proposal) {
  void platform.selectProposal(proposal, taskId.value)
}

const initializing = ref(true)
async function load() {
  await platform.refreshMe()
  await platform.loadWorkspace()
  initializing.value=false
}

onMounted(() => {
  compareIds.value = []
  void load()
})
watch(taskId, () => {
  compareIds.value = []
  void load()
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
    <LoadingState v-if="initializing || platform.isLoading" label="Загружаем данные…" :compact="!!currentRequest"/>
    <div v-if="!currentRequest && !platform.isLoading && !initializing && !platform.error" class="surface empty-block">
      <h2>Запрос не найден</h2>
      <RouterLink class="button primary" to="/dashboard">Вернуться к обзору</RouterLink>
    </div>
    <template v-else-if="currentRequest">
<div class="page-intro">
<div>
<RouterLink class="back-link" :to="`/request/${currentRequest.id}`">
<AppIcon name="back" :size="17" /> К запросу</RouterLink>
<span class="eyebrow">СРАВНЕНИЕ</span>
<h1>Сравнение предложений</h1>
<p>{{ currentRequest.title }} · {{ currentRequest.budget }} · {{ currentRequest.timeline }}</p>
<label>Сортировка<select v-model="sort">
  <option value="price">Сначала дешевле</option>
  <option value="date">Сначала ближе срок сдачи</option>
  <option value="match">По соответствию задаче</option>
</select></label>
</div>
</div>
      <div class="compare-select">
<span>Выберите до трёх специалистов:</span>
<label v-for="proposal in requestProposals" :key="proposal.id">
<input type="checkbox" :checked="compareIds.includes(proposal.id)" @change="toggleCompare(proposal.id)" />{{ workspace.developerFor(proposal.developerId).name }}</label>
</div>
      <div class="compare-grid">
        <article v-for="proposal in sorted" :key="proposal.id" class="surface compare-card">
          <div class="proposal-person">
<span class="person-avatar" :class="workspace.developerFor(proposal.developerId).color">{{ workspace.developerFor(proposal.developerId).initials }}</span>
<div>
<strong>{{ workspace.developerFor(proposal.developerId).name }}</strong>
<small>{{ workspace.developerFor(proposal.developerId).title }}</small>
</div>
</div>
          <div class="compare-field">
<OfferSummary v-if="proposal.offer" :offer="proposal.offer" :currency="currentRequest.currency"/>
<p v-else>Цена и сроки пока не предложены</p>
</div>
<div class="compare-field">
<span>ОБЪЯСНЕНИЕ ПОДБОРА</span>
<p>{{ proposal.approach }}</p>
</div>
          <div class="compare-field">
<span>РЕЗУЛЬТАТ MATCHING</span>
<p>{{ proposal.outcome }}</p>
</div>
          <MatchEvidence :details="proposal.evidence" />
          <div class="compare-field">
<span>ПРОФИЛЬ</span>
<strong>{{ proposal.duration }} · {{ proposal.price }}</strong>
</div>
          <RouterLink class="subtle-link" :to="`/specialist/${proposal.developerId}`">Открыть профиль <AppIcon name="arrow" :size="16" />
</RouterLink>
          <button v-if="proposal.status === 'accepted' && currentRequest.status === 'review'" class="button primary full" @click="selectProposal(proposal)">Выбрать специалиста</button>
          <RouterLink v-else-if="proposal.status === 'selected'" class="button primary" :to="`/request/${currentRequest.id}`">К внедрению</RouterLink>
          <span v-else-if="proposal.status === 'declined'" class="status">Отклик закрыт</span>
          <span v-else-if="proposal.status === 'pending'" class="status">Ожидает ответа исполнителя</span>
        </article>
      </div>
    </template>
  </div>
</template>
