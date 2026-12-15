<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import CopilotAnswer from '../components/CopilotAnswer.vue'
import { apiRequest, ApiError, platformApi } from '../services/api'
import { questionBody, scopes, transcript, type Reply, type Scope, type Turn } from '../services/copilot'
import type { KnowledgeDocument } from '../services/knowledge'
import { displayDate, type CompanyReport } from '../services/management'
import { useWorkspaceStore } from '../stores/workspace'

const workspace = useWorkspaceStore()
const route = useRoute()
const scope = ref<Scope>(route.query.document ? 'documents' : route.query.report ? 'diagnostics' : 'all')
const source = ref(String(route.query.document || route.query.report || ''))
const months = ref([3,6,12].includes(Number(route.query.months)) ? Number(route.query.months) : 6)
const turns = ref<Turn[]>([])
const text = ref(route.query.intent === 'model' ? 'Где узкое место и каков эффект по сохранённой модели процесса?' : scope.value === 'all' && route.query.intent === 'priority' ? 'Что автоматизировать в первую очередь и почему?' : '')
const error = ref('')
const unavailable = ref(false)
const fetching = ref(true)
const input = ref<HTMLTextAreaElement>()
const feed = ref<HTMLElement>()
const busy = ref(false)
const pending = ref('')
const follow = ref<Turn>()
const report = ref<CompanyReport>()
const docs = ref<{id:string;title:string}[]>([])
const reports = ref<{id:string;title:string}[]>([])
const choices = computed(() => scope.value === 'documents' ? docs.value : reports.value)
const selected = computed(() => choices.value.find(x => x.id === source.value)?.title)
const isLibrary = computed(() => ['documents','diagnostics'].includes(scope.value))
const icons = { all:'grid', management:'sales', documents:'documents', diagnostics:'spark' }
const promptList = computed(() => {
  if (scope.value === 'documents') return [
    ['network','Модель','Какие этапы, зависимости и узкие места есть в сохранённой модели?'],
    ['flag','Проверить риски','Какие риски есть у сохранённой модели и что проверить до внедрения?'],
    ['sales','Сценарии','Сравни сценарии внедрения по модели и покажи график эффекта.'],
    ['file','Условия','Какие сроки и условия указаны в документе?'],
    ['users','Роли','Кто отвечает за выполнение процесса по регламенту?'],
  ]
  if (scope.value === 'diagnostics') return [
    ['flag','Риски','Какие риски выявила диагностика?'],
    ['network','Решение','Какое решение предложено по итогам диагностики?'],
  ]
  return [
    ['network','Приоритеты','Что автоматизировать в первую очередь?'],
    ['flag','Риски пилота','Какие риски и узкие места есть в моделях процессов?'],
    ['sales','Сравнить сценарии','Сравни сценарии для сохранённых моделей процессов.'],
    ['clock','Сроки','Какие проекты требуют внимания?'],
    ['ruble','Финансы','Какой бюджет у активных пилотов?'],
    ['sales','Динамика','Как менялись показатели по месяцам?'],
  ]
})
let controller: AbortController | undefined
const lastTurn = computed(() => turns.value.at(-1))
const automatic = computed(() => /^(?:а |и |почему|подробнее|поясни|что дальше|как это|кто за это|сравни их)/i.test(text.value.trim()))
const context = computed(() => follow.value ?? (automatic.value ? lastTurn.value : undefined))
const continuing = computed(() => context.value && context.value.scope===scope.value && context.value.source===source.value &&
  context.value.reply.months===months.value && context.value.reply.topic !== 'blocked')
const standalone = ref(false)
type Topic = {
  question: string; scope: Scope; months: number; document_id: string; diagnostic_id: string; previous: string[] | null
}
const saved = ref<Topic | null>(null)
const saving = ref(false)
const memoryStatus = ref('')
async function memory(action: 'GET' | 'POST' | 'DELETE') {
  const turn = lastTurn.value
  if (saving.value || (action === 'POST' && !turn)) return
  saving.value = true
  memoryStatus.value = ''
  try {
    const body = action === 'POST' && turn ? {
      ...questionBody(turn.question, turn.scope, turn.reply.months, turn.source), previous: turn.previous,
    } : undefined
    const result = await apiRequest<{ topic: Topic | null } | boolean>('/copilot/memory', {
      method: action, body: JSON.stringify(body),
    })
    saved.value = typeof result === 'boolean' ? null : result.topic
    if (action !== 'GET') memoryStatus.value = saved.value ? 'Тема сохранена' : 'Тема удалена'
  } catch {
    memoryStatus.value = 'Память недоступна. Обновите страницу.'
  } finally {
    saving.value = false
  }
}
function resume(topic: Topic) {
  choose(topic.scope)
  months.value = topic.months
  source.value = topic.document_id || topic.diagnostic_id || ''
  text.value = topic.question
  standalone.value = true
  void ask(topic.previous ?? [])
}

onMounted(() => { void memory('GET'); void loadSources() })
async function loadSources() {
  fetching.value=true
  const values = await Promise.allSettled([
    apiRequest<CompanyReport>('/management'), apiRequest<KnowledgeDocument[]>('/knowledge'), platformApi.listDiagnostics(),
  ])
  if (values[0].status === 'fulfilled') report.value = values[0].value
  if (values[1].status === 'fulfilled') docs.value = values[1].value
  if (values[2].status === 'fulfilled') reports.value = values[2].value
    .filter(d => d.status === 'COMPLETED' && (!workspace.companyId || d.company_id === workspace.companyId))
    .map(d => ({ id:d.id, title:(d.task_draft?.title || 'Диагностика') + (d.created_at ? ' · ' + displayDate(d.created_at) : '') }))
  unavailable.value = values.some(r => r.status === 'rejected')
  fetching.value=false
}
onUnmounted(() => controller?.abort())
function choose(key: Scope) {
  scope.value = key
  source.value = ''
  follow.value = undefined
  error.value = ''
}
function prompt(question:string) {
  text.value=question
  input.value?.focus({preventScroll:true})
  input.value?.scrollIntoView({block:'center'})
}
function clearChat() {
  turns.value = []
  text.value = error.value = ''
  follow.value = undefined
  standalone.value = false
  input.value?.focus()
}
function refine(turn: Turn) {
  scope.value = turn.scope
  months.value = turn.reply.months
  source.value = turn.source
  standalone.value = false
  follow.value = turn
  input.value?.focus()
  input.value?.scrollIntoView({block:'center'})
}
function retry(turn: Turn) {
  refine(turn)
  text.value = turn.question
  void ask(turn.previous)
}
async function ask(previous?: string[]) {
  if (busy.value || !text.value.trim()) return
  const body = questionBody(text.value, scope.value, months.value, source.value, standalone.value ? undefined : context.value)
  if (previous) body.previous = previous
  const target = source.value
  pending.value = body.question
  error.value = text.value = ''
  busy.value = true
  const request = new AbortController()
  controller = request
  await nextTick()
  feed.value?.lastElementChild?.scrollIntoView({ block:'nearest' })
  try {
    const reply = await apiRequest<Reply>('/copilot', { method:'POST', body:JSON.stringify(body), signal:request.signal }, 110000)
    if (request.signal.aborted) return
    turns.value.push({ question:body.question, scope:body.scope, source:target, previous:body.previous, reply })
    follow.value = undefined
    standalone.value = false
  } catch (e) {
    text.value = body.question
    if (!request.signal.aborted) error.value = e instanceof ApiError ? e.message : 'Не удалось получить ответ. Повторите вопрос.'
  } finally {
    controller = undefined
    pending.value = ''
    busy.value = false
    await nextTick()
    if (error.value || request.signal.aborted) input.value?.focus()
    else if (!request.signal.aborted) feed.value?.lastElementChild?.scrollIntoView({ block:'start' })
  }
}
function download() {
  const link = document.createElement('a')
  link.download = 'vector-copilot.txt'
  link.href = URL.createObjectURL(new Blob([transcript(turns.value)], { type:'text/plain;charset=utf-8' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}
</script>

<template>
  <div class="page-wrap copilot">
    <header class="section-heading">
      <h1>Копилот руководителя</h1>
      <div class="toolbar">
        <button v-if="turns.length" class="icon-button" title="Скачать диалог" aria-label="Скачать диалог" @click="download"><AppIcon name="download" /></button>
        <button v-if="turns.length" class="button outline" :disabled="busy" @click="clearChat"><AppIcon name="plus" /> Новый диалог</button>
      </div>
    </header>
    <div class="layout">
      <aside class="surface filters" aria-label="Источники ответа">
        <h2>Где искать</h2>
        <div class="scope-list">
          <button v-for="(title,key) in scopes" :key="key" :disabled="busy" :aria-pressed="scope === key" @click="choose(key)">
            <AppIcon :name="icons[key]" :size="18" />{{ title }}
            <AppIcon v-if="scope === key" name="check" :size="16" class="selected" />
          </button>
        </div>
        <label v-if="isLibrary">{{ scope === 'documents' ? 'Документ' : 'Завершённый отчёт' }}
          <select v-model="source" :disabled="busy" @change="follow=undefined">
            <option value="">Все доступные</option>
            <option v-if="source && !selected" :value="source">Выбранный источник</option>
            <option v-for="entry in choices" :key="entry.id" :value="entry.id">{{ entry.title }}</option>
          </select>
        </label>
        <div v-else class="period">
          <b>Период аналитики</b>
          <div>
            <button v-for="n in [3,6,12]" :key="n" :aria-pressed="n === months" :disabled="busy" @click="months=n;follow=undefined">{{ n }} мес.</button>
          </div>
        </div>
        <section v-if="saved || lastTurn || memoryStatus" class="summary memory" aria-label="Память копилота">
          <b>Память копилота</b>
          <template v-if="saved">
            <span>{{ saved.question }}</span>
            <button type="button" class="text-button" :disabled="busy || saving || !!text.trim()" @click="resume(saved)">Повторить по свежим данным</button>
            <button type="button" class="text-button" :disabled="busy || saving" @click="memory('DELETE')">Удалить тему</button>
          </template>
          <button v-if="lastTurn && lastTurn.reply.topic !== 'blocked'" class="text-button" :disabled="busy || saving" @click="memory('POST')">
            {{ saved ? 'Заменить последней темой' : 'Запомнить тему' }}
          </button>
          <small>По вашему выбору в компании сохраняются последний вопрос, до двух предыдущих вопросов по теме и фильтры. Ответы не сохраняются.</small>
          <small v-if="memoryStatus" role="status">{{ memoryStatus }}</small>
        </section>
        <small v-if="fetching" role="status">Обновляем источники…</small>
        <div v-else-if="unavailable">
          <small>Часть данных недоступна. Проверьте профиль компании.</small>
          <button class="text-button" @click="loadSources">Обновить источники</button>
        </div>
        <section v-else class="summary">
          <small>{{ report?.company || workspace.profile.company }}</small>
          <RouterLink to="/management">Проектов в пилоте <b>{{ report?.portfolio.running ?? '—' }}</b></RouterLink>
          <RouterLink to="/knowledge">Документов <b>{{ docs.length }}</b></RouterLink>
          <RouterLink to="/diagnostics">Завершено из последних 50 диагностик <b>{{ reports.length }}</b></RouterLink>
        </section>
      </aside>

      <section class="conversation-area" :class="{start:!turns.length && !busy}" aria-label="Диалог с копилотом">
        <div v-if="!turns.length && !busy" class="intro">
          <div class="emblem"><AppIcon name="copilot" :size="30"/></div>
          <div>
            <h2>{{ isLibrary ? 'Что найти в материалах?' : 'Какое решение вы принимаете?' }}</h2>
            <p>Выберите источники и задайте вопрос. В ответе можно проверить факты и расчёты.</p>
          </div>
        </div>
        <div ref="feed" class="feed">
          <CopilotAnswer v-for="(turn,i) in turns" :key="i" :turn="turn" :busy="busy" @follow="refine(turn)" @retry="retry(turn)" />
          <div v-if="busy" class="surface waiting" role="status">
            <p>{{ pending }}</p><div><i />Проверяю источники и готовлю ответ…</div>
          </div>
        </div>
        <div class="composer">
          <p v-if="error" role="alert">{{ error }}</p>
          <div v-if="continuing && !standalone && !busy" class="continuing">
            <span>Уточнение · {{ context?.question }}</span>
            <button type="button" class="icon-button" title="Новая тема" aria-label="Новая тема" @click="standalone=true;follow=undefined"><AppIcon name="close" :size="16" /></button>
          </div>
          <form @submit.prevent="ask()">
            <textarea ref="input" v-model="text" :disabled="busy" maxlength="600" rows="2" placeholder="Например, где команда теряет больше всего времени?" aria-label="Вопрос копилоту" @keydown.enter.exact.prevent="!$event.isComposing && ask()" />
            <div class="bottom">
              <span>{{ selected || scopes[scope] }}</span>
              <small><span class="key-tip">Shift + Enter · новая строка · </span>{{ text.length }} / 600</small>
              <button v-if="busy" type="button" class="button quiet" @click="controller?.abort()">Отменить</button>
              <button v-else type="submit" class="button primary" :disabled="!text.trim()" aria-label="Отправить вопрос"><AppIcon name="send" /></button>
            </div>
          </form>
          <small class="privacy"><AppIcon name="lock" :size="14" /> Вопрос и выбранные отрывки доступны настроенной модели. Проверяйте ответы по ссылкам.</small>
        </div>
        <div v-if="!turns.length && !busy" class="suggestions" role="group" aria-label="Примеры вопросов">
          <button v-for="[icon, label, q] in promptList" :key="q" @click="prompt(q!)">
            <b><AppIcon :name="icon!" :size="18"/>{{ label }}</b><span>{{ q }}</span>
          </button>
        </div>
      </section>
    </div>
  </div>
</template>
<style scoped src="../design/copilot.css"></style>
