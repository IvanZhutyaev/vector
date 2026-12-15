<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import ProcessGraph from './ProcessGraph.vue'
import AppIcon from './AppIcon.vue'
import ModelTiming from './ModelTiming.vue'
import { ApiError, apiRequest } from '../services/api'
import { format } from '../services/demo'
import { rub, paybackText } from '../services/economics'
import { newPlan, newStep, projection, removeStep, serialize, type Snapshot, type Plan, type Discovery } from '../services/discovery'
import type { KnowledgeDocument } from '../services/knowledge'

const props = defineProps<{ doc: KnowledgeDocument }>()
const dialog = ref<HTMLDialogElement>()
const history = ref<Snapshot['history']>([])
const viewed = ref(0)
const latest = computed(() => history.value[0]?.revision ?? 0)
const plans = ref<Plan[]>([])
const index = ref(0)
const plan = computed(() => plans.value[index.value])
const stats = computed(() => plan.value && projection(plan.value))
const analysis = ref<Discovery>()
const status = ref('')
const error = ref('')
const busy = ref('')
const ready = ref(false)
const original = ref('[]')
const dirty = computed(() => JSON.stringify(serialize(plans.value)) !== original.value)
const historical = computed(() => viewed.value > 0 && viewed.value !== latest.value)
function focusStep(i: number) {
  const input = dialog.value?.querySelectorAll<HTMLTextAreaElement>('.operation .node:first-child textarea')[i]
  input?.focus({ preventScroll: true })
  input?.scrollIntoView({ block: 'center' })
}
const base = computed(() => '/knowledge/' + props.doc.id)
const labels = { local: 'Локальная модель', gigachat: 'GigaChat', fallback: 'Модель недоступна · разбор по правилам', rules: 'Разбор по правилам' }
const parameters = [
  { key: 'volume', label: 'Операций в месяц', min: 1, max: 1e6 },
  { key: 'hourly', label: 'Ставка, ₽/ч', min: 0, max: 1e6 },
  { key: 'conversion', label: 'Доля экономии, %', min: 0, max: 100 },
  { key: 'monthly', label: 'Сопровождение, ₽/мес.', min: 0, max: 1e10 },
  { key: 'upfront', label: 'Внедрение, ₽', min: 0, max: 1e10 },
] as const
const sides = [
  { action: 'action', role: 'role', time: 'minutes', heading: 'Сейчас', hint: 'Текущее действие' },
  { action: 'proposal', role: 'owner', time: 'target', heading: 'После внедрения', hint: 'Предлагаемое изменение' },
] as const
function discard() {
  return !dirty.value || confirm('Закрыть черновик без сохранения изменений?')
}
onBeforeRouteLeave(() => !dialog.value?.open || (!busy.value && discard()))
function warn(e: BeforeUnloadEvent) {
  if (dialog.value?.open && dirty.value) { e.preventDefault(); e.returnValue = true }
}
onMounted(() => window.addEventListener('beforeunload', warn))
onUnmounted(() => window.removeEventListener('beforeunload', warn))

async function run(label: string, operation: () => Promise<void>) {
  if (busy.value) return
  status.value = error.value = ''
  busy.value = label
  dialog.value?.scrollTo(0, 0)
  try { await operation() }
  catch (e) { error.value = e instanceof Error ? e.message : 'Не удалось получить модель.' }
  finally { busy.value = '' }
}
function checkVersion(version: number) {
  if (version !== props.doc.version) throw new ApiError('Документ изменён. Обновите страницу для получения новой версии.', 409)
}
async function load(revision?: number) {
  const snapshot = await apiRequest<Snapshot>(base.value + '/processes' + (revision ? '?revision=' + revision : ''))
  checkVersion(snapshot.version)
  history.value = snapshot.history
  viewed.value = snapshot.revision
  plans.value = snapshot.processes
  original.value = JSON.stringify(serialize(plans.value))
  index.value = 0
  analysis.value = undefined
  ready.value = true
}
function open(position = 1) {
  ready.value = false
  plans.value = []
  history.value = []
  analysis.value = undefined
  viewed.value = 0
  original.value = '[]'
  dialog.value?.showModal()
  void run('Получаем модели…', async () => {
    await load()
    if (plans.value[position - 1]) index.value = position - 1
  })
}
defineExpose({ open })
function switchVersion(event: Event) {
  const input = event.target as HTMLSelectElement
  const revision = Number(input.value)
  input.value = String(viewed.value)
  if (discard()) void run('Загружаем версию…', () => load(revision))
}
function discover() {
  if (!discard()) return
  void run('Разбираем действия, роли и зависимости…', async () => {
    const data = await apiRequest<Discovery>(base.value + '/discover', { method: 'POST' }, 110000)
    checkVersion(data.version)
    analysis.value = data
    index.value = 0
    plans.value = data.processes
    original.value = '[]'
    viewed.value = 0
    if (!data.processes.length) status.value = 'Не удалось выделить действия. Уточните документ или добавьте процесс вручную.'
  })
}
function addProcess() {
  index.value = plans.value.length
  plans.value.push(newPlan())
}
function dropProcess() {
  if (!confirm('Убрать процесс из черновика?')) return
  plans.value.splice(index.value, 1)
  index.value = Math.max(0, index.value - 1)
}
function save() {
  const invalid = plans.value.findIndex(p => !p.name.trim() || p.steps.some(s => !s.action.trim()))
  if (invalid >= 0) {
    dialog.value?.scrollTo(0, 0)
    index.value = invalid
    error.value = 'Заполните название процесса и текущие действия каждого этапа.'
    return
  }
  void run('Сохраняем версию…', async () => {
    const saved = await apiRequest<Snapshot>(base.value + '/processes', {
      method: 'POST', body: JSON.stringify({ version: props.doc.version, revision: latest.value, processes: serialize(plans.value) }),
    })
    history.value = [{ revision: saved.revision, created_at: new Date().toISOString() }, ...history.value].slice(0, 20)
    viewed.value = saved.revision
    plans.value = saved.processes
    original.value = JSON.stringify(serialize(saved.processes))
    status.value = 'Версия ' + saved.revision + ' сохранена. Данные доступны копилоту.'
    analysis.value = undefined
  })
}
</script>

<template>
  <dialog ref="dialog" aria-labelledby="process-title" @cancel="(busy || !discard()) && $event.preventDefault()">
    <div class="top">
      <div>
        <small>{{ doc.title }} · Документ v{{ doc.version }}</small>
        <h2 id="process-title">Модели процессов</h2>
      </div>
      <button class="icon-button" aria-label="Закрыть модели" :disabled="!!busy" @click="discard() && dialog?.close()"><AppIcon name="close" /></button>
    </div>
    <div v-if="busy" class="message" role="status">{{ busy }}</div>
    <p v-if="error" class="message alert" role="alert">{{ error }}</p>
    <p v-if="status && !busy" class="message" role="status">{{ status }}</p>
    <fieldset v-if="ready" :disabled="!!busy">
      <div class="tools">
        <button class="button primary" @click="discover"><AppIcon name="spark" />{{ plans.length ? 'Повторить анализ' : 'Анализировать документ' }}</button>
        <button class="text-button" :disabled="plans.length >= 6" @click="addProcess"><AppIcon name="plus" />Добавить процесс</button>
        <select v-if="history.length" :value="viewed" aria-label="История версий" @change="switchVersion">
          <option v-if="!viewed" disabled :value="0">Черновик</option>
          <option v-for="rev in history" :key="rev.revision" :value="rev.revision">Версия {{ rev.revision }} · {{ new Date(rev.created_at).toLocaleString('ru') }}</option>
        </select>
      </div>
      <p v-if="!plans.length" class="intro">Запустите анализ, чтобы найти процессы и сравнить текущие действия с предложениями по автоматизации. Фрагменты могут передаваться настроенному провайдеру ИИ. Сохранение выполняется отдельно.</p>
      <div v-if="analysis" class="message">
        <b>{{ labels[analysis.provider] }}</b> · Фрагментов {{ analysis.total }} · Обработано моделью строк {{ analysis.assisted }}
        <ModelTiming :result="analysis" />
        <p v-if="analysis.blocked">Защитный фильтр исключил фрагментов — {{ analysis.blocked }}.</p>
        <p v-if="analysis.omitted">В схему не вошло строк — {{ analysis.omitted }}. Проверьте полноту разбора.</p>
      </div>
      <template v-if="plan && stats">
        <div class="tabs" role="group" aria-label="Найденные процессы">
          <button v-for="(p, i) in plans" :key="i" :aria-pressed="index === i" @click="index = i">{{ i+1 }} · {{ p.name || 'Новый процесс' }}</button>
        </div>
        <div class="title-row">
          <input v-model.trim="plan.name" maxlength="100" aria-label="Название процесса" placeholder="Название процесса" />
          <button v-if="plans.length > 1" class="text-button danger" @click="dropProcess">Убрать процесс</button>
        </div>
        <div class="metrics" aria-live="polite">
          <div><small>Минут на операцию</small><b>{{ stats.before === null ? '—' : format(stats.before) }} → {{ stats.after === null ? '—' : format(stats.after) }}</b></div>
          <div><small>Резерв за месяц</small><b>{{ stats.hours === null ? 'Нет замеров' : format(stats.hours) + ' ч' }}</b></div>
          <div><small>Эффект за месяц</small><b>{{ stats.net === null ? 'Нет данных' : rub(stats.net) }}</b></div>
          <div><small>Первый год</small><b>{{ stats.full ? rub(stats.full.annual) : 'Нет данных' }}</b></div>
        </div>
        <div class="parameters">
          <label v-for="field in parameters" :key="field.key">{{ field.label }}
            <input v-model.number="plan[field.key]" type="number" placeholder="Не задано" :min="field.min" :max="field.max" :step="field.key === 'volume' ? 1 : 'any'" />
          </label>
        </div>
        <p v-if="stats.full">Окупаемость · {{ paybackText(stats.full.payback) }}</p>
        <p v-if="stats.hours !== null && stats.hours < 0" class="danger">Нагрузка растёт. Пересмотрите план изменений.</p>
        <ProcessGraph :key="index" :plan="plan" :longest="stats.longest" @select="focusStep" />
        <p class="note">Резерв равен разнице трудозатрат до и после, умноженной на объём и делённой на 60. Параллельные работы суммируются. Эффект учитывает ставку, долю реально сэкономленного времени и сопровождение.</p>
        <p class="note">Проверьте роли, порядок и замеры по цитатам. Изменения после внедрения — гипотезы для пилота. Пустое поле означает отсутствие данных, ноль — отсутствие ручной работы.</p>
        <section v-for="(step, i) in plan.steps" :key="i" class="operation">
          <div class="step-head">
            <strong>Этап {{ i+1 }}</strong>
            <span v-if="stats.longest > 0 && step.minutes === stats.longest" class="tag">Узкое место по замерам</span>
            <button type="button" class="text-button danger" :disabled="plan.steps.length < 2" @click="removeStep(plan, i)">Удалить этап</button>
          </div>
          <div v-if="i" class="edges">
            <span>{{ step.depends.length ? 'Зависит от' : 'Независимый старт' }}</span>
            <label v-for="n in i" :key="n" :title="plan.steps[n-1]?.action">
              <input v-model="step.depends" type="checkbox" :value="n" />{{ n }}
            </label>
          </div>
          <div class="pair">
            <div v-for="side in sides" :key="side.time" class="node">
              <b>{{ side.heading }}</b>
              <textarea v-model.trim="step[side.action]" :aria-label="side.hint + ' ' + (i+1)" :placeholder="side.hint" :maxlength="side.time === 'minutes' ? 160 : 240" rows="2" />
              <div class="inputs">
                <label>Исполнитель<input v-model.trim="step[side.role]" maxlength="80" placeholder="Уточните роль" /></label>
                <label>Минут<input type="number" v-model.number="step[side.time]" min="0" max="1440" step="any" placeholder="—" /></label>
              </div>
            </div>
            <AppIcon name="arrow" class="transition" />
          </div>
          <details v-if="step.source">
            <summary>{{ step.location }} · Фрагмент {{ step.source }} · Цитата</summary>
            <blockquote>{{ step.quote }}</blockquote>
          </details>
          <small v-else>Добавлено вручную</small>
        </section>
        <button class="text-button" :disabled="plan.steps.length >= 10" @click="plan.steps.push(newStep(plan.steps.length))"><AppIcon name="plus" />Добавить этап</button>
        <div class="commit">
          <span>{{ dirty ? 'Есть несохранённые изменения' : historical ? 'Предыдущая версия' : 'Сохранено' }} · {{ plans.length }} из 6 процессов</span>
          <RouterLink v-if="latest && !dirty && !busy && !historical" class="text-button" :to="{path:'/copilot',query:{document:doc.id,intent:'model',position:index+1}}">Спросить копилота <AppIcon name="arrow" /></RouterLink>
          <button class="button primary" :disabled="!dirty && !historical" @click="save">Сохранить новую версию</button>
        </div>
      </template>
    </fieldset>
  </dialog>
</template>

<style scoped>
dialog { background:var(--canvas); color:var(--ink); width:min(1100px,96vw); max-width:100%; max-height:94dvh; border:0; border-radius:22px; padding:0 clamp(12px,2.4vw,28px); overscroll-behavior:contain }
dialog::backdrop { background:#09163188; backdrop-filter:blur(4px) }
fieldset { margin:0; border:none; padding:0; min-width:0 }
.top,.tools,.commit,.title-row,.step-head,.edges,.edges label,.tabs { display:flex; align-items:center; gap:12px; flex-wrap:wrap }
.top,.commit { padding:16px 0; justify-content:space-between; background:var(--canvas); position:sticky; z-index:2 }
.top { top:0; flex-wrap:nowrap }
.top small { overflow-wrap:anywhere }
.tools select,.step-head button { margin-left:auto; width:auto }
.tools select { max-width:100%; font-size:.86rem }
.commit { bottom:0; border-top:1px solid var(--line); font-size:.84rem }
.tabs { margin:18px 0 12px }
.tabs button { overflow-wrap:anywhere; max-width:100%; padding:8px 14px; border-radius:12px; border:1px solid var(--line); background:white; font-size:.9rem; font-weight:700 }
.tabs [aria-pressed=true] { color:white; background:var(--primary) }
.title-row input { flex:1; font-weight:740 }
.message,.intro { margin:8px 0 20px; padding:14px; border-radius:14px; background:var(--tint); color:var(--depth); font-size:.9rem }
.intro { margin-top:20px; background:white; padding:24px; max-width:75ch }
.danger,.alert { color:var(--danger) }
.metrics,.parameters,.pair,.inputs { display:grid; gap:10px; grid-template-columns:repeat(4,minmax(0,1fr)); margin:12px 0 }
.metrics div,.operation { display:grid; padding:16px; border-radius:16px; background:white; border:1px solid var(--line) }
.metrics b { font-size:clamp(1rem,1.8vw,1.4rem); color:var(--primary) }
.parameters { grid-template-columns:repeat(auto-fit,minmax(155px,1fr)) }
label,.edges,.note { font-size:.82rem }
input:not([type=checkbox]),textarea { min-height:40px; padding:8px 10px; border-radius:10px; font-size:.92rem }
.note { margin-top:8px }
.operation { margin-top:14px; padding:10px 16px }
.tag { background:#fff0d9; color:#843c09; border-radius:8px; padding:4px 8px; font-weight:700; font-size:.76rem }
.pair { position:relative; gap:36px; grid-template-columns:repeat(2,minmax(0,1fr)) }
.node { display:grid; gap:8px; padding:12px; border-radius:14px; background:var(--tint); color:var(--depth) }
.node + .node { background:#e9f8f2; color:#13604d }
.transition { position:absolute; left:50%; top:50%; transform:translate(-50%,-50%); color:var(--muted) }
.inputs { grid-template-columns:minmax(0,1fr) 100px; margin:0 }
summary { color:var(--primary); cursor:pointer; padding:5px 0; font-size:.84rem }
blockquote { overflow-wrap:anywhere; margin:8px 0; padding:10px; font-size:.9rem; border-left:3px solid var(--primary) }
@media(max-width:680px){
  .metrics { grid-template-columns:repeat(2,minmax(0,1fr)) }
  .pair { grid-template-columns:minmax(0,1fr); gap:28px }
  .transition { transform:translate(-50%,-50%) rotate(90deg) }
  .tools select { margin:0 }
  .commit,.top { position:static }
  .inputs { grid-template-columns:minmax(0,1fr) 74px }
  .operation { padding:8px }
  .step-head { gap:5px }
}
</style>
