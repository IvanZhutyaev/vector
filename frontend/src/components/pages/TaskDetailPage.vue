<script setup lang="ts">
import LoadingState from '../LoadingState.vue'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import LaunchDraft from '../LaunchDraft.vue'
import OfferSummary from '../OfferSummary.vue'
import OfferEditor from '../OfferEditor.vue'
import MatchChat from '../MatchChat.vue'
import PilotOverview from '../PilotOverview.vue'
import PilotFeedback from '../PilotFeedback.vue'
import { assess, progress } from '../../services/implementation'
import MatchEvidence from '../MatchEvidence.vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore, type Proposal } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { money, pilotStatusText, requestStatusText } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()
const route = useRoute()
const router = useRouter()

const taskId = computed(() => String(route.params.id || ''))
const isDeveloper = computed(() => workspace.profile.role === 'developer')
const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
const currentRequest = computed(() => requests.value.find(r => r.id === taskId.value))
const requestProposals = computed(() => workspace.proposals.filter(p => p.requestId === currentRequest.value?.id))
const ownProposals = computed(() => workspace.proposals.filter(p => p.developerId === 'self'))
const currentInvitation = computed(() => ownProposals.value.find(p => p.requestId === currentRequest.value?.id))
const currentPilot = computed(() => (currentRequest.value ? platform.pilots[currentRequest.value.id] : undefined))

function toggleSaved(rid: string) {
  workspace.saved = workspace.saved.includes(rid)
    ? workspace.saved.filter(value => value !== rid)
    : [...workspace.saved, rid]
  workspace.notify(workspace.saved.includes(rid) ? 'Добавлено в сохранённое' : 'Удалено из сохранённого')
}
function decline(rid: string) {
  if (!workspace.declined.includes(rid)) workspace.declined.push(rid)
  workspace.notify('Возможность скрыта')
  void router.push('/opportunities')
}
function explainProposal(proposal: Proposal) {
  void platform.explainProposal(proposal.matchId)
}
function selectProposal(proposal: Proposal) {
  void platform.selectProposal(proposal, taskId.value)
}
function respondToInvitation(decision: 'accept' | 'decline') {
  void platform.respondToInvitation(taskId.value, decision)
}

const selected = computed(() => requestProposals.value.find(p=>p.status==='selected'))
const events = computed(() => platform.pilotEvents[currentPilot.value?.id ?? ''] ?? [])
const canSubmit = computed(() => {
  const pilot = currentPilot.value
  return pilot && (!pilot.nda_required || pilot.nda_accepted) &&
    events.value.length && progress(events.value).every(p=>p.report)
})
const canAccept = computed(() => {
  const p = currentPilot.value
  return p && assess(p.kpi_snapshot,p.results).every(k=>k.met===true ||
    (k.met===null && platform.pilotNote[p.id]?.trim()))
})

const initializing = ref(true)
const reload = ref(0)
function load() { reload.value++ }

watch([taskId, reload], async ([id], _, onCleanup) => {
  let stale = false
  onCleanup(() => { stale = true })
  initializing.value = true
  await platform.refreshMe()
  if (stale) return
  await platform.loadWorkspace()
  if (stale) return
  initializing.value = false
  if (currentRequest.value?.status === 'selected' || currentRequest.value?.status === 'cancelled') {
    await platform.loadPilot(id)
  }
}, { immediate: true })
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
<div class="page-intro detail-intro">
        <div>
<RouterLink class="back-link" :to="isDeveloper ? '/opportunities' : '/requests'">
<AppIcon name="back" :size="17" /> {{ isDeveloper ? 'К возможностям' : 'К запросам' }}</RouterLink>
<span class="eyebrow">{{ currentRequest.category }} · {{ currentRequest.posted }}</span>
<h1>{{ currentRequest.title }}</h1>
<p>{{ currentRequest.company }} · {{ currentRequest.industry }}</p>
</div>
        <div class="proposal-actions">
          <span class="status" :class="currentRequest.status">{{ currentPilot ? pilotStatusText(currentPilot.status) : requestStatusText(currentRequest) }}</span>
          <button class="button quiet" :disabled="platform.isLoading" @click="load">Обновить</button>
        </div>
      </div>
      <div class="detail-grid">
        <div class="detail-main">
          <section class="surface content-section">
            <h2>О бизнесе и задаче</h2>
            <details v-if="currentRequest.kpis?.length && !currentPilot">
              <summary>Критерии приёмки · {{ currentRequest.kpis.length }}</summary>
              <ul class="kpi-list">
                <li v-for="k in assess(currentRequest.kpis)" :key="k.name">
                  <strong>{{ k.name }} · {{ k.sign }} {{ k.target ?? '—' }} {{ k.unit }}</strong>
                  <p>{{ k.measurement_method }}</p>
                </li>
              </ul>
            </details>
            <div class="content-block">
<span>ПРОБЛЕМА</span>
<p style="white-space:pre-line">{{ currentRequest.problem }}</p>
</div>
            <div v-if="currentRequest.process" class="content-block">
<span>ТЕКУЩИЙ ПРОЦЕСС</span>
<p>{{ currentRequest.process }}</p>
</div>
            <div v-if="currentRequest.outcome" class="content-block">
<span>ЖЕЛАЕМЫЙ РЕЗУЛЬТАТ</span>
<p>{{ currentRequest.outcome }}</p>
</div>
          </section>
          <section v-if="currentRequest.status === 'draft'" class="surface content-section">
            <h2>Личный черновик</h2>
            <p>Задача видна только вам. Она ещё не опубликована и подбор исполнителей не запущен.</p>
            <LaunchDraft v-if="!isDeveloper" :key="currentRequest.id" :id="currentRequest.id" @published="load"/>
            <RouterLink class="text-button" to="/copilot">Вернуться к копилоту</RouterLink>
          </section>
          <section v-else-if="!isDeveloper" class="surface content-section">
            <div class="section-heading">
<div>
<span class="eyebrow">ПОДБОР</span>
<h2>Подходящие специалисты</h2>
</div>
<RouterLink v-if="requestProposals.length > 1" class="subtle-link" :to="`/compare/${currentRequest.id}`">Сравнить <AppIcon name="arrow" :size="16" />
</RouterLink>
</div>
            <div v-if="requestProposals.length" class="proposal-list">
              <article v-for="proposal in requestProposals" :key="proposal.id" class="proposal-row">
                <div class="proposal-person">
<span class="person-avatar" :class="workspace.developerFor(proposal.developerId).color">{{ workspace.developerFor(proposal.developerId).initials }}</span>
<div>
<strong>{{ workspace.developerFor(proposal.developerId).name }}</strong>
<small>{{ workspace.developerFor(proposal.developerId).title }}</small>
</div>
</div>
                <OfferSummary v-if="proposal.offer" :offer="proposal.offer" :currency="currentRequest.currency"/>
                <p v-else-if="proposal.status==='accepted'">Стоимость и срок пилота пока не предложены.</p>
                <p>{{ proposal.approach }}</p>
                <MatchEvidence :details="proposal.evidence" />
<p v-if="platform.matchExplanations[proposal.matchId]" class="demo-note">
<strong>Почему этот исполнитель:</strong> {{ platform.matchExplanations[proposal.matchId].text }}<template v-if="platform.matchExplanations[proposal.matchId].demo"> (демо-режим)</template>
</p>
                <div class="proposal-meta">
<span>{{ proposal.duration }}</span>
<strong>{{ proposal.price }}</strong>
<span v-if="proposal.status === 'selected'" class="status selected">Выбран</span>
</div>
                <div class="proposal-actions">
<button v-if="!isDeveloper" class="button quiet" type="button" :disabled="platform.explainingMatch === proposal.matchId" @click="explainProposal(proposal)">{{ platform.explainingMatch === proposal.matchId ? 'Думаю…' : 'Объяснить ИИ' }}</button>
<RouterLink class="button quiet" :to="`/specialist/${proposal.developerId}`">Профиль</RouterLink>
<button v-if="proposal.status === 'accepted' && currentRequest.status === 'review'" class="button outline" @click="selectProposal(proposal)">Выбрать специалиста</button>
<span v-else-if="proposal.status === 'pending'" class="status">Ожидает ответа</span>
</div>
              </article>
            </div>
            <div v-else class="empty-block">
<p>Подходящих специалистов пока нет. Matching учитывает навыки и подтверждённые данные профилей.</p>
</div>
          </section>
          <section v-else class="surface content-section">
            <h2>Приглашение</h2>
            <p v-if="currentInvitation">Вы получили персональное приглашение по результатам matching. {{ currentInvitation.approach }}</p>
            <p v-else>На эту задачу пока нет приглашения для вашего профиля.</p>
            <div v-if="currentInvitation?.status === 'pending'" class="form-actions">
<button class="button quiet" type="button" @click="respondToInvitation('decline')">Отклонить</button>
<button class="button primary" type="button" @click="respondToInvitation('accept')">Принять приглашение <AppIcon name="arrow" :size="17" />
</button>
</div>
            <span v-else-if="currentInvitation?.status === 'accepted'" class="status selected">Приглашение принято · ожидается решение заказчика</span>
            <span v-else-if="currentInvitation?.status === 'selected'" class="status selected">Вы выбраны для проекта</span>
            <template v-else-if="['open', 'review'].includes(currentRequest.status)">
              <p>Нет персонального приглашения — вы можете откликнуться самостоятельно: заказчик увидит ваш профиль и Match Score.</p>
              <div class="form-actions">
<button class="button primary" type="button" :disabled="platform.isLoading" @click="platform.applyToTask(currentRequest.id)">Откликнуться на задачу <AppIcon name="arrow" :size="17" />
</button>
</div>
            </template>
            <OfferEditor v-if="currentInvitation && ['accepted','selected'].includes(currentInvitation.status)" :key="currentInvitation.id" :proposal="currentInvitation" :task="currentRequest"/>
          </section>
          <MatchChat :proposals="requestProposals" :currency="currentRequest.currency" :is-developer="isDeveloper" />
          <section v-if="!isDeveloper && currentRequest.status !== 'draft'" class="surface content-section">
            <div class="section-heading">
<div>
<span class="eyebrow">БЕЗОПАСНЫЙ ПИЛОТ</span>
<h2>Пилотное внедрение</h2>
</div>
</div>
            <template v-if="currentRequest.status === 'selected' && !currentPilot">
              <p>Исполнитель выбран. Запустите ограниченный пилот с согласованной стоимостью — KPI уже зафиксированы в задаче.</p>
              <div class="field-row">
<label>Согласованная стоимость пилота <input v-if="!selected?.offer" v-model="platform.pilotAmount[currentRequest.id]" type="number" min="1" step="0.01" placeholder="Сумма" />
<strong v-else>{{ money(selected.offer.amount,currentRequest.currency) }} · зафиксирована при выборе</strong>
</label>
</div>
              <label class="check-line">
<input v-model="platform.pilotNdaRequired[currentRequest.id]" type="checkbox" /> Требуется соглашение о конфиденциальности (NDA)</label>
              <div class="form-actions">
<button class="button primary" type="button" :disabled="platform.isLoading" @click="platform.createPilot(currentRequest.id)">Запустить пилот <AppIcon name="arrow" :size="17" />
</button>
</div>
            </template>
            <template v-else-if="currentPilot">
              <PilotOverview :pilot="currentPilot" :events="events" :deadline="currentRequest.deadline" :is-developer="isDeveloper" />
              <p v-if="currentPilot.status === 'REVISION_REQUESTED'">Исполнитель дорабатывает результат по вашему комментарию.</p>
              <p v-else-if="currentPilot.status === 'ACCEPTED'">Результат принят. Подтверждение зафиксировано и повлияет на Trust Score исполнителя.</p>
              <p v-else-if="currentPilot.status === 'CANCELLED'">Пилот отменён.</p>
              <PilotFeedback :pilot="currentPilot" :is-developer="isDeveloper" />
              <div v-if="['ACTIVE','REVISION_REQUESTED'].includes(currentPilot.status)" class="form-actions">
                <label>Причина отмены<input v-model="platform.pilotNote[currentPilot.id]" /></label>
                <button class="button quiet" :disabled="!platform.pilotNote[currentPilot.id]?.trim()" @click="platform.decidePilotAction(currentRequest.id, 'cancel')">Отменить пилот</button>
              </div>
              <template v-if="currentPilot.status === 'SUBMITTED'">
                <div class="field-row">
<label>Комментарий к решению <input v-model="platform.pilotNote[currentPilot.id]" placeholder="Необязательно для принятия" />
</label>
</div>

                <div class="field-row" v-if="currentPilot.deadline_exception_reason !== 'CUSTOMER_DELAY' && currentPilot.deadline_exception_reason !== 'SCOPE_CHANGE'">
<label>Исключение по сроку <select v-model="platform.pilotException[currentPilot.id]">
<option value="NONE">Нет</option>
<option value="CUSTOMER_DELAY">Задержка на стороне заказчика</option>
<option value="SCOPE_CHANGE">Согласованное изменение объёма</option>
</select>
</label>
</div>
                <div class="form-actions">
<button class="button quiet" type="button" @click="platform.decidePilotAction(currentRequest.id, 'cancel')">Отменить пилот</button>
<button class="button quiet" type="button" @click="platform.decidePilotAction(currentRequest.id, 'revise')">На доработку</button>
<button class="button primary" type="button" :disabled="!canAccept" @click="platform.decidePilotAction(currentRequest.id, 'accept')">Принять результат <AppIcon name="check" :size="17" />
</button>
</div>
              </template>
            </template>
            <p v-else>Пилот появится после выбора исполнителя.</p>
          </section>
          <section v-else-if="isDeveloper" class="surface content-section">
            <div class="section-heading">
<div>
<span class="eyebrow">ВАШ ПИЛОТ</span>
<h2>Выполнение</h2>
</div>
</div>
            <template v-if="currentPilot">
              <PilotOverview :pilot="currentPilot" :events="events" :deadline="currentRequest.deadline" :is-developer="isDeveloper" />
              <template v-if="canSubmit && ['ACTIVE', 'REVISION_REQUESTED'].includes(currentPilot.status)">
                <div v-if="currentPilot.kpi_snapshot?.length" class="content-block">
<span>Введите фактические значения KPI</span>
<div v-for="kpi in currentPilot.kpi_snapshot" :key="kpi.name" class="field-row">
<label>{{ kpi.name }} <small>цель: {{ kpi.target ?? '—' }} {{ kpi.unit || '' }}</small>
<input v-model="platform.kpiInputs[currentPilot.id][kpi.name]" type="number" step="any" placeholder="Фактическое значение" />
</label>
<label>Источник замера <input v-model="platform.kpiNotes[currentPilot.id][kpi.name]" maxlength="240" placeholder="Например, журнал 100 заявок" /></label>
</div>
</div>
                <div class="form-actions">
<button class="button primary" type="button" :disabled="platform.isLoading" @click="platform.submitPilotResults(currentRequest.id)">Передать результат заказчику <AppIcon name="arrow" :size="17" />
</button>
</div>
              </template>
              <p v-else-if="currentPilot.status === 'SUBMITTED'">Результат передан заказчику и ожидает проверки.</p>
              <p v-else-if="currentPilot.status === 'ACCEPTED'">Пилот принят заказчиком. Проект завершён.</p>
              <p v-else-if="currentPilot.status === 'CANCELLED'">Пилот отменён.</p>
              <PilotFeedback :pilot="currentPilot" :is-developer="isDeveloper" />
            </template>
            <p v-else>Пилот будет создан заказчиком после выбора вас исполнителем.</p>
          </section>
        </div>
        <aside class="detail-side">
          <section class="surface facts-card">
            <span class="eyebrow">УСЛОВИЯ ПРОЕКТА</span>
            <div class="fact">
<span>Бюджет</span>
<strong>{{ currentRequest.budget }}</strong>
</div>
            <div class="fact">
<span>Срок</span>
<strong>{{ currentRequest.timeline }}</strong>
</div>
            <div class="fact">
<span>Направление</span>
<strong>{{ currentRequest.category }}</strong>
</div>
            <template v-if="isDeveloper">
<div class="side-actions">
<button class="text-button" @click="toggleSaved(currentRequest.id)">
<AppIcon name="bookmark" :size="17" /> {{ workspace.saved.includes(currentRequest.id) ? 'Сохранено' : 'Сохранить' }}</button>
<button class="text-button" @click="decline(currentRequest.id)">
<AppIcon name="close" :size="17" /> Не подходит</button>
</div>
</template>
            <RouterLink v-else-if="requestProposals.length > 1" class="button dark full" :to="`/compare/${currentRequest.id}`">Сравнить специалистов <AppIcon name="arrow" :size="17" />
</RouterLink>
          </section>
          <section class="surface company-card">
<span class="eyebrow">КОМПАНИЯ</span>
<div class="company-logo">{{ currentRequest.company.slice(0, 1) }}</div>
<h3>{{ currentRequest.company }}</h3>
<p>{{ currentRequest.industry }}</p>
<p v-if="!isDeveloper && currentRequest.company === workspace.profile.company">{{ workspace.profile.description }}</p>
</section>
        </aside>
      </div>
    </template>
  </div>
</template>
