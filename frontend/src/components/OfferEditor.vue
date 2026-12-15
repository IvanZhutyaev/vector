<script setup lang="ts">
import { ref } from 'vue'
import { platformApi } from '../services/api'
import { localInput } from '../services/implementation'
import type { Proposal, Request } from '../stores/workspace'
import { useWorkspaceStore } from '../stores/workspace'
import OfferSummary from './OfferSummary.vue'

const props = defineProps<{ proposal: Proposal; task: Request }>()
const workspace = useWorkspaceStore()
const error = ref('')
const busy = ref(false)
const editing = ref(false)
function original() {
  const o = props.proposal.offer
  return {
    revision: o?.revision ?? 0, amount: o?.amount ?? '', scope: o?.scope ?? '',
    deadline: localInput(o?.deadline ?? props.task.deadline),
    milestones: o?.milestones.map(m => ({title:m.title, due:localInput(m.due)})) ?? [{title:'',due:''}],
  }
}
const form = ref(original())
function edit() {
  form.value = original()
  error.value = ''
  editing.value = true
}
async function submit() {
  if (busy.value) return
  const draft = form.value
  const dates = [Date.now(), ...draft.milestones.map(m => Date.parse(m.due)), Date.parse(draft.deadline)]
  if (dates.some((date,i) => !Number.isFinite(date) || (i > 0 && date <= dates[i-1]!))) {
    error.value = 'Укажите будущие даты по порядку. Сдача должна быть позже последней контрольной точки.'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const offer = await platformApi.saveOffer(props.proposal.matchId, {
      revision:draft.revision, amount:Number(draft.amount), scope:draft.scope,
      deadline:new Date(draft.deadline).toISOString(),
      milestones:draft.milestones.map(m => ({title:m.title, due:new Date(m.due).toISOString()})),
    })
    const current = workspace.proposals.find(p => p.matchId === props.proposal.matchId)
    if (current) current.offer = offer
    editing.value = false
    workspace.notify('Условия отправлены заказчику')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось сохранить предложение'
  } finally { busy.value = false }
}
</script>

<template>
  <OfferSummary v-if="proposal.offer && !editing" :offer="proposal.offer" :currency="task.currency"/>
  <template v-if="proposal.status === 'accepted'">
    <button v-if="!editing" class="button primary" @click="edit">{{ proposal.offer ? 'Изменить предложение' : 'Предложить условия' }}</button>
    <form v-else class="editor" :inert="busy" @submit.prevent="submit">
      <h3>Условия пилота</h3>
      <p>Бюджет заказчика {{ task.budget }}. Даты указаны по местному времени.</p>
      <div class="pair">
        <label>Стоимость пилота, {{ task.currency }}<input v-model="form.amount" type="number" step="0.01" min="0.01" required></label>
        <label>Финальная сдача<input v-model="form.deadline" type="datetime-local" :max="localInput(task.deadline)" required></label>
      </div>
      <label>Что получит заказчик<textarea v-model.trim="form.scope" rows="3" maxlength="1500" required /></label>
      <h3>Контрольные точки</h3>
      <div v-for="(point,i) in form.milestones" :key="i" class="pair">
        <label>Этап {{ i+1 }}<input v-model.trim="point.title" maxlength="140" placeholder="Например, прототип" required></label>
        <label>Срок этапа {{ i+1 }}<input v-model="point.due" type="datetime-local" :max="form.deadline" required></label>
        <button v-if="form.milestones.length>1" type="button" class="text-button" @click="form.milestones.splice(i,1)">Убрать этап {{ i+1 }}</button>
      </div>
      <button v-if="form.milestones.length<8" type="button" class="text-button" @click="form.milestones.push({title:'',due:''})">+ Добавить этап</button>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="form-actions">
        <button type="button" class="button quiet" @click="editing=false">Отмена</button>
        <button class="button primary">Отправить предложение</button>
      </div>
    </form>
  </template>
</template>

<style scoped>
.editor,.pair { display:grid; gap:14px; grid-template-columns:minmax(0,1fr) }
.pair { grid-template-columns:repeat(auto-fit,minmax(min(100%,220px),1fr)); align-items:end }
.editor label { display:grid; gap:6px; min-width:0 }
.editor input { min-width:0; width:100% }
.editor [role=alert] { color:#9b3521 }
</style>
