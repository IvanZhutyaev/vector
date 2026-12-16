<script setup lang="ts">
import PitchGuide from '../components/PitchGuide.vue'
import PitchReset from '../components/PitchReset.vue'
import LoadingState from '../components/LoadingState.vue'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ProcessFlow from '../components/ProcessFlow.vue'
import { documents, measurements, withMeasurements, workload } from '../services/sever'
import { templates, type Step } from '../services/processTemplates'
import { fitSteps, modelText, totals } from '../services/processModel'
import ProcessModel from '../components/ProcessModel.vue'
import BusinessMap from '../components/BusinessMap.vue'
import PilotDemo from '../components/PilotDemo.vue'
import type { Inputs } from '../services/description'
import type { Process } from '../services/business'
import { useWorkspaceStore } from '../stores/workspace'
import { apiRequest } from '../services/api'
import { brief, format, impact, type Scenario } from '../services/demo'
import EconomicsPanel from '../components/EconomicsPanel.vue'
import { demoCosts, economicsText } from '../services/economics'
import AppIcon from '../components/AppIcon.vue'
import '../design/demo.css'

const props = defineProps<{ offlineCatalog?: Scenario[] }>()
const workspace = import.meta.env.VITE_PITCH === '1' ? null : useWorkspaceStore()
const catalog = ref<Scenario[]>([])
const processes = ref<Process[]>([])
const active = ref('')
const selected = computed(() => processes.value.find(item => item.scenario.id === active.value))
const current = computed(() => selected.value?.scenario)
const route = useRoute()
const router = useRouter()
const tabs = [
  { hash: '', label: 'Карта бизнеса', icon: 'network' },
  { hash: '#process', label: 'Схема', icon: 'grid' },
  { hash: '#estimate', label: 'Расчёт и ТЗ', icon: 'sliders' },
  { hash: '#pilot', label: 'Пилот', icon: 'flag' },
]
const stage = computed(() => tabs.find(tab => tab.hash === route.hash)?.hash ?? '')
const presenting = ref(false)
function togglePresentation() {
  presenting.value = !presenting.value
  window.scrollTo(0, 0)
}
function leavePresentation(event: KeyboardEvent) {
  if (event.key === 'Escape' && presenting.value && !document.querySelector('dialog[open]')) togglePresentation()
}
watch(stage, () => { presenting.value = false })
onMounted(() => window.addEventListener('keydown', leavePresentation))
onUnmounted(() => window.removeEventListener('keydown', leavePresentation))
const night = ref(!props.offlineCatalog && localStorage.getItem('vector.demo.theme') === 'night')
watch(night, value => !props.offlineCatalog && localStorage.setItem('vector.demo.theme', value ? 'night' : 'day'))
const heading = ref<HTMLElement>()
watch(stage, () => heading.value?.focus({ preventScroll: true }), { flush: 'post' })
const step = ref(0)
const costs = computed(() => selected.value?.costs ?? demoCosts())
const projection = computed(() => result.value ? economicsText(result.value.saved, costs.value) : '')
const titles = ['Расчёт эффекта', 'План пилота', 'Техзадание']
const failed = ref(false)
const result = computed(() => current.value && impact(current.value))
const fields = [
  { key: 'volume', label: 'за месяц', suffix: '', min: 10, max: 5000, step: 10 },
  { key: 'minutes', label: 'Время на операцию', suffix: ' мин', min: 1, max: 60, step: 0.01 },
  { key: 'reduction', label: 'Цель по сокращению времени', suffix: '%', min: 0, max: 100, step: 0.01 },
] as const
const panel = ref<HTMLElement>()
const edits = ref<Record<string, Step[]>>({})
const revision = ref(0)
const template = computed(() => templates[active.value])
const breakdown = computed(() => {
  const steps = edits.value[active.value] ?? template.value?.steps
  return steps && current.value ? fitSteps(steps, current.value) : []
})
const source = computed(() => {
  const index = measurements.findIndex(m => m.id === active.value)
  const part = documents.find(doc => doc.title === workload.title)?.parts[index]
  return part && { ...part, title: workload.title }
})
const evidence = computed(() => {
  const doc = documents.find(doc => doc.title === template.value?.document)
  return doc?.parts.slice(1).map(part => ({ ...part, title: doc.title }))
})
function changeModel(steps: Step[]) {
  if (!current.value) return
  const { minutes, reduction } = totals(steps)
  edits.value[active.value] = steps
  Object.assign(current.value, { minutes, reduction })
}

function choose(id: string) {
  if (active.value !== id) {
    active.value = id
    step.value = 0
  }
}

function estimate(id?: string, values?: Inputs) {
  if (id) choose(id)
  if (current.value && values) Object.assign(current.value, values)
  step.value = 0
  void router.push('/demo#estimate')
}

function reset() {
  const initial = catalog.value.find(item => item.id === active.value)
  if (initial && selected.value) {
    delete edits.value[active.value]
    revision.value++
    selected.value.scenario = { ...initial }
    selected.value.costs = demoCosts()
  }
}

async function load() {
  failed.value = false
  try {
    catalog.value = (props.offlineCatalog ?? await apiRequest<Scenario[]>('/demo/scenarios')).map(withMeasurements)
    if (!catalog.value[0]) throw new Error('Empty catalog')
    processes.value = catalog.value.map(item => ({ scenario: { ...item }, costs: demoCosts() }))
    choose(catalog.value.find(s => s.id === 'inventory')?.id ?? catalog.value[0].id)
  } catch {
    failed.value = true
  }
}

function show(index: number) {
  step.value = index
  panel.value?.focus({ preventScroll: true })
  if ((panel.value?.getBoundingClientRect().top || 0) < 0) panel.value?.scrollIntoView({ block: 'start' })
}

function showEconomics() {
  const input = document.querySelector<HTMLInputElement>('.showcase .cost-fields input')
  input?.focus({ preventScroll: true })
  input?.scrollIntoView({ block: 'center' })
}

function printBrief() {
  window.print()
}

function download() {
  if (!current.value) return
  const extra = projection.value ? `\n## Экономика внедрения (пример)\n\n${projection.value}\n` : ''
  const flow = breakdown.value.length ? '\n' + modelText(breakdown.value, current.value.volume, costs.value.hourly) + '\n' : ''
  const url = URL.createObjectURL(new Blob([brief(current.value), flow, extra], { type: 'text/markdown;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'vector-' + current.value.id + '.md'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

onMounted(load)
</script>

<template>
  <div class="showcase" :class="{ night, presenting }">
    <div class="showcase-header">
      <header class="showcase-nav">
        <RouterLink class="wordmark" to="/demo">вектор<span class="wordmark-period">.</span></RouterLink>
        <PitchGuide v-if="offlineCatalog" />
        <span v-else class="demo-badge">Демо</span>
        <nav class="demo-tabs" aria-label="Разделы демо">
          <RouterLink v-for="tab in tabs" :key="tab.hash" :to="'/demo' + tab.hash"
                      :class="{ chosen: stage === tab.hash }" :aria-current-value="stage === tab.hash ? 'page' : 'false'">
            <AppIcon :name="tab.icon" :size="18" />{{ tab.label }}
          </RouterLink>
        </nav>
        <div class="demo-account">
          <button class="icon-button" :aria-label="night ? 'Светлая тема' : 'Тёмная тема'" @click="night = !night">
            <AppIcon :name="night ? 'sun' : 'moon'" :size="19" />
          </button>
          <PitchReset v-if="offlineCatalog" />
          <template v-else-if="!workspace?.registered">
            <RouterLink to="/login" class="text-button">Войти</RouterLink>
            <RouterLink to="/register" class="button primary">Регистрация <AppIcon name="arrow" :size="17" /></RouterLink>
          </template>
          <RouterLink v-else to="/dashboard" class="button primary">В кабинет <AppIcon name="arrow" :size="17" /></RouterLink>
        </div>
      </header>
    </div>
    <main ref="heading" tabindex="-1">
      <section v-if="failed" class="surface empty-block" role="alert">
        <p>Примеры временно недоступны. Проверьте соединение и попробуйте ещё раз.</p>
        <button class="button primary" @click="load">Повторить</button>
      </section>
      <template v-else-if="current && result && selected">
        <BusinessMap v-if="!stage" :processes="processes" :active="active"
                     @select="choose" @next="estimate" />
        <PilotDemo v-else-if="stage === '#pilot'" :scenario="current" :costs="costs" />
        <template v-else>
          <div class="stage-heading">
            <template v-if="stage === '#process'">
              <div><h1>{{ template?.title || current.title }}</h1>
                <p>«Север» · {{ format(current.volume) }} операций в месяц · {{ presenting ? 'Демонстрационные данные' : 'Выберите этап для разбора' }}</p>
              </div>
              <div class="model-actions">
                <button class="text-button" :aria-pressed="presenting" @click="togglePresentation">
                  <AppIcon :name="presenting ? 'close' : 'present'" /> {{ presenting ? 'Завершить показ' : 'Режим показа' }}
                </button>
                <button v-if="!presenting" class="text-button" @click="reset"><AppIcon name="reset" /> Сбросить параметры</button>
                <button class="button primary" @click="estimate()">Расчёт и ТЗ <AppIcon name="arrow" /></button>
              </div>
            </template>
            <div v-else><h1>Расчёт и ТЗ</h1><p>Настройте параметры и подготовьте задание для исполнителя.</p></div>
          </div>
          <div class="demo-picker" role="group" aria-label="Бизнес-процесс">
            <button v-for="item in catalog" :key="item.id" :aria-pressed="current.id === item.id"
                    @click="choose(item.id)">
              <AppIcon :name="item.id" /> {{ item.label }}
            </button>
          </div>

          <template v-if="stage === '#process'">
            <ProcessModel v-if="breakdown.length && source" :key="active + revision" :steps="breakdown" :volume="current.volume"
                          :hourly="costs.hourly" :costs="costs" :source="source" :evidence="evidence" @change="changeModel" />
            <p v-else>Для этого процесса пока нет поэтапных замеров.</p>
          </template>
          <div v-else ref="panel" class="demo-grid" tabindex="-1">
            <section class="demo-editor">
              <nav aria-label="Этапы демо">
                <button v-for="(title, i) in titles" :key="title" :aria-current="i === step ? 'step' : undefined"
                        @click="show(i)"><b>{{ i+1 }}</b>{{ title }}</button>
              </nav>
              <div class="demo-body" :key="current.id + step">
                <template v-if="step === 0">
                  <div class="demo-problem">
                    <h2>{{ current.title }}</h2>
                    <button class="icon-button" aria-label="Сбросить параметры" title="Сбросить параметры"
                            @click="reset"><AppIcon name="reset" :size="18" /></button>
                  </div>
                  <p>{{ current.problem }}</p>
                  <RouterLink v-if="template" class="text-button" to="/demo#process">Изменить этапы на схеме <AppIcon name="arrow" /></RouterLink>
                  <label v-for="field in fields" :key="field.key" class="demo-control">
                    <span>{{ field.key === 'volume' ? current.operation + ' ' : '' }}{{ field.label }}</span>
                    <strong>{{ format(current[field.key]) }}{{ field.suffix }}</strong>
                    <input v-model.number="current[field.key]" type="range" :min="field.min" :max="field.max" :step="field.step"
                           :aria-valuetext="format(current[field.key]) + field.suffix"
                           :style="{ '--fill': (current[field.key]-field.min)/(field.max-field.min)*100+'%' }" />
                  </label>
                </template>

                <template v-else-if="step === 1">
                  <h2>{{ current.title }}</h2>
                  <p>{{ current.solution }}</p>
                  <ProcessFlow :steps="current.steps.map(text => ({text}))" title="План пилота" />
                  <div class="demo-note-box"><b>Риск пилота</b> {{ current.risk }} {{ current.safeguard }}</div>
                </template>

                <template v-else>
                  <h2>{{ current.title }}</h2>
                  <p>{{ current.solution }}</p>
                  <div class="tag-row"><span v-for="skill in current.skills" :key="skill">{{ skill }}</span></div>
                  <h3>Критерии приёмки</h3>
                  <div class="demo-criterion">
                    <AppIcon name="clock" /> <span>{{ current.metric }}</span>
                    <b>{{ format(current.minutes) }} → {{ format(result.target) }} мин</b>
                  </div>
                  <p>Сравните среднее время на сопоставимых выборках до и после пилота. Доля ошибок не должна вырасти.</p>
                  <p class="demo-note-box">В файл войдут этапы внедрения, исходные данные, расчёт, риски и критерии приёмки.</p>
                </template>
              </div>

              <div v-if="step === 0" class="instant-result"><span>Можно освободить</span><b>{{ format(result.saved) }} ч/мес.</b></div>
              <div class="demo-actions">
                <button v-if="step" class="text-button" @click="show(step-1)"><AppIcon name="back" /> Назад</button>
                <small v-else>Примерные данные</small>
                <button v-if="step < 2" class="button primary" @click="show(step+1)">
                  {{ step ? 'Сформировать ТЗ' : 'Посмотреть план' }} <AppIcon name="arrow" />
                </button>
                <div v-else class="export-actions">
                  <button class="button quiet" @click="download"><AppIcon name="download" /> Скачать ТЗ · MD</button>
                  <button class="button quiet" @click="printBrief">Печать / PDF</button>
                  <RouterLink to="/demo#pilot" class="button primary">Подобрать исполнителя <AppIcon name="arrow" /></RouterLink>
                </div>
              </div>
            </section>

            <aside class="demo-impact" aria-label="Расчёт за месяц">
              <div class="impact-top"><span><AppIcon name="spark" :size="18" /> Потенциал автоматизации</span><b>За месяц</b></div>
              <div class="impact-gauge" aria-hidden="true">
                <svg viewBox="0 0 320 168">
                  <defs>
                    <linearGradient id="arc">
                      <stop stop-color="#6482ff" /><stop offset=".55" stop-color="#75e8ff" /><stop offset="1" stop-color="#9dffe5" />
                    </linearGradient>
                  </defs>
                  <path d="M18 157 A142 142 0 0 1 302 157" stroke="#ffffff22" />
                  <path d="M18 157 A142 142 0 0 1 302 157" pathLength="100" stroke="url(#arc)" :stroke-dasharray="current.reduction+' 101'" />
                  <path v-for="tick in 51" :key="tick" :transform="'rotate('+((tick-1)*3.6-90)+' 160 157)'"
                        :d="tick % 5 === 1 ? 'M160 33v10' : 'M160 33v5'" stroke="#c4d6ff" stroke-width="1" opacity=".6" />
                  <circle cx="160" cy="15" r="6" fill="white" :transform="'rotate('+(current.reduction*1.8-90)+' 160 157)'" />
                </svg>
                <strong>{{ format(result.saved) }}<span> ч</span></strong>
                <span>можно освободить</span>
              </div>
              <div class="sr-only" aria-live="polite">Можно освободить {{ format(result.saved) }} ч в месяц</div>
              <div class="impact-comparison">
                <div><small>Сейчас</small><b>{{ format(result.before) }} ч</b></div>
                <AppIcon name="arrow" />
                <div><small>Цель</small><b>{{ format(result.after) }} ч</b></div>
                <span>−{{ format(current.reduction) }}%</span>
              </div>
              <details>
                <summary>Как посчитано</summary>
                <p>{{ format(current.volume) }} операций × {{ format(current.minutes) }} мин ÷ 60 × {{ format(current.reduction) }}% = {{ format(result.saved) }} ч.</p>
              </details>
              <p>Это прогноз для выбранных условий. Фактический эффект покажет пилот.</p>
              <button type="button" class="to-economics" @click="showEconomics">Рассчитать ROI и окупаемость <AppIcon name="arrow" :size="16" /></button>
            </aside>
          </div>
          <RouterLink class="text-button" to="/demo/finance"><AppIcon name="sales" /> Подобрать портфель автоматизации «Севера» <AppIcon name="arrow" /></RouterLink>
          <EconomicsPanel v-if="stage === '#estimate'" v-model="selected.costs" :hours="result.saved" />
        </template>
        <article v-if="stage === '#estimate'" class="print-brief">
          <div class="print-head"><b class="wordmark">вектор<span class="wordmark-period">.</span></b>Демонстрационное ТЗ · {{ current.label }}</div>
          <h1>{{ current.title }}</h1>
          <p>{{ current.problem }}</p>
          <div class="print-numbers">
            <div>Сейчас за месяц<strong>{{ format(result.before) }} ч</strong></div>
            <div>Цель за месяц<strong>{{ format(result.after) }} ч</strong></div>
            <div>Можно освободить<strong>{{ format(result.saved) }} ч</strong></div>
          </div>
          <p>{{ format(current.volume) }} операций × {{ format(current.minutes) }} мин ÷ 60 × {{ format(current.reduction) }}% = {{ format(result.saved) }} ч в месяц.</p>
          <template v-if="projection"><h2>Экономика внедрения · пример</h2><p>{{ projection }}</p></template>
          <h2>Предлагаемое решение</h2>
          <p>{{ current.solution }}</p>
          <template v-if="breakdown.length">
            <h2>Модель процесса до и после внедрения</h2>
            <ol><li v-for="(row, i) in breakdown" :key="i">{{ row.before.title }} ({{ row.before.role }}, {{ format(row.before.minutes) }} мин) → {{ row.after.title }} ({{ row.after.role }}, {{ format(row.after.minutes) }} мин)</li></ol>
          </template>
          <h2>План пилота</h2>
          <ol><li v-for="action in current.steps" :key="action">{{ action }}</li></ol>
          <h2>Критерии приёмки</h2>
          <p>{{ current.metric }} — с {{ format(current.minutes) }} до {{ format(result.target) }} мин. Сравнить среднее время на сопоставимых выборках. Доля ошибок не должна вырасти.</p>
          <h2>Риск и контроль</h2><p>{{ current.risk }} {{ current.safeguard }}</p>
          <h2>Навыки исполнителя</h2><p>{{ current.skills.join(', ') }}</p>
          <small>Значения рассчитаны по выбранным параметрам. Фактический результат нужно проверить в пилоте.</small>
        </article>
        <footer v-if="stage && !offlineCatalog">
          <div><h2>Хотите разобрать свою задачу?</h2><p>Опишите процесс и получите черновик запроса для специалистов.</p></div>
          <RouterLink class="button dark" :to="workspace?.registered ? (workspace.profile.role === 'developer' ? '/opportunities' : '/new-request') : '/register'">
            {{ workspace?.registered && workspace.profile.role === 'developer' ? 'К возможностям' : 'Начать диагностику' }} <AppIcon name="arrow" />
          </RouterLink>
        </footer>
      </template>
      <LoadingState v-else label="Готовим карту процессов…"/>
    </main>
  </div>
</template>
