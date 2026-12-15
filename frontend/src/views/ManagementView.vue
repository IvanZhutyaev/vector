<script setup lang="ts">
import ReportExport from '../components/ReportExport.vue'
import { useWorkspaceStore } from '../stores/workspace'
import { managementReport } from '../services/reports/model'
import LoadingState from '../components/LoadingState.vue'
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import ManagementHistory from '../components/ManagementHistory.vue'
import ManagementPortfolio from '../components/ManagementPortfolio.vue'
import EconomicsPanel from '../components/EconomicsPanel.vue'
import { apiRequest, ApiError } from '../services/api'
import { taskStatus, amount, asHours, displayDate, fmt, groupProcesses, reportCSV, totals, type CompanyReport, type Priority } from '../services/management'
import { managementDemo } from '../services/managementDemo'
import { demoCosts, rub, type Costs } from '../services/economics'

const live = ref<CompanyReport>()
const demo = ref(false)
const example = managementDemo()
const data = computed(() => demo.value ? example : live.value)
const requestedMonths = Number(useRoute().query.months)
const period = ref([3,6,12].includes(requestedMonths) ? requestedMonths : 6)
const history = computed(() => data.value?.history.slice(-period.value) ?? [])
const summary = computed(() => totals(history.value))
const portfolio = computed(() => data.value?.portfolio)
const empty = computed(() => {
  const p = portfolio.value
  return p && !p.selection && !p.assigned && !p.running && !p.completed && !data.value?.opportunities.length
})
const loading = ref(false)
const error = ref('')
const companyNeeded = ref(false)
const sortBy = ref<'saved'|'hours'>('saved')
const groups = computed(() => groupProcesses(data.value?.opportunities ?? []))
const choices = ref<Record<string,string>>({})
const included = ref<string[]>([])
const expanded = ref('')
const costs = ref<Costs>(blankCosts())
let liveScenario: { costs: Costs; choices: Record<string, string>; included: string[]; sort: 'hours' | 'saved' } | undefined
const forecastPanel = ref<HTMLElement>()
const priorities = computed(() => Array.from(groups.value, ([group, variants]) => {
  const row = variants.find(v => v.key === choices.value[group]) ?? variants[0]!
  return { ...row, group, variants }
}).sort((a,b) => (b[sortBy.value] ?? -1) - (a[sortBy.value] ?? -1) || (b.hours ?? -1) - (a.hours ?? -1)))
const peak = computed(() => priorities.value[0]?.[sortBy.value] || 1)
const hours = computed(() => priorities.value.reduce((sum,p) => sum + (included.value.includes(p.key) ? p.saved ?? 0 : 0), 0))
const capacity = computed(() => priorities.value.filter(p => p.saved != null))
const totalPotential = computed(() => capacity.value.reduce((sum, p) => sum + p.saved!, 0))
function blankCosts(): Costs {
  return { hourly: '', conversion: '', upfront: '', monthly: '' }
}
function resetSelection() {
  choices.value = {}
  included.value = capacity.value.map(v => v.key)
  expanded.value = ''
}
function toggleDemo() {
  if (!demo.value) {
    liveScenario = { costs: costs.value, choices: choices.value, included: included.value, sort: sortBy.value }
    demo.value = true
    costs.value = demoCosts()
    sortBy.value = 'saved'
    resetSelection()
  } else if (liveScenario) {
    demo.value = false
    costs.value = liveScenario.costs
    choices.value = liveScenario.choices
    included.value = liveScenario.included
    sortBy.value = liveScenario.sort
    expanded.value = ''
    liveScenario = undefined
  }
}
async function load() {
  loading.value = true
  error.value = ''
  companyNeeded.value = false
  try {
    live.value = await apiRequest<CompanyReport>('/management')
    resetSelection()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось обновить отчёт. Проверьте соединение.'
    companyNeeded.value = e instanceof ApiError && e.status === 403
    if (companyNeeded.value) live.value = undefined
  } finally { loading.value = false }
}
onMounted(load)
function changeSource(row: Priority, group: string, key: string) {
  const wasSelected = included.value.includes(row.key)
  included.value = included.value.filter(k => k !== row.key)
  choices.value = { ...choices.value, [group]: key }
  const next = groups.value.get(group)?.find(v => v.key === key)
  if (next?.saved && (wasSelected || !row.saved)) included.value.push(key)
}
const workspace = useWorkspaceStore()
function buildReport() {
  return managementReport(data.value!,history.value,priorities.value,included.value,costs.value,
    demo.value || workspace.profile.email.endsWith('@demo.invalid'))
}
function exportReport() {
  if (!data.value) return
  const csv = reportCSV(data.value, history.value, priorities.value, included.value, costs.value, demo.value)
  const link = document.createElement('a')
  link.download = 'vector-' + (demo.value ? 'demo-' : '') + 'management-' + data.value.as_of.slice(0,10) + '.csv'
  link.href = URL.createObjectURL(new Blob([csv], { type:'text/csv;charset=utf-8' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}
function overdue(deadline: string) {
  return Date.parse(deadline) < Date.parse(data.value!.as_of)
}
</script>

<template>
  <div class="page-wrap management">
    <div class="top">
      <div>
        <h1>Панель руководителя</h1>
        <div v-if="data" class="company"><span v-if="demo" class="badge">Демо</span>{{ data.company }} <span>·</span> {{ displayDate(data.as_of) }}</div>
      </div>
      <div class="tools">
        <RouterLink v-if="data" :to="demo?'/demo/finance':'/finance'" class="button quiet"><AppIcon name="ruble"/>Финансовый план</RouterLink>
        <RouterLink v-if="!demo && data" class="button primary" :to="{path:'/copilot',query:{months:period}}"><AppIcon name="copilot" /> Спросить копилота</RouterLink>
        <button class="button quiet" :disabled="loading" @click="toggleDemo">
          <AppIcon :name="demo ? 'building' : 'spark'" />{{ demo ? 'Мои данные' : 'Пример отчёта' }}
        </button>
        <button v-if="!demo" class="icon-button" aria-label="Обновить отчёт" title="Обновить отчёт" :disabled="loading" @click="load"><AppIcon name="reset" /></button>
        <button v-if="data" class="button quiet" title="Скачать сводку и прогноз в CSV" @click="exportReport">CSV</button>
        <ReportExport v-if="data" :disabled="loading" :build="buildReport"/>
      </div>
    </div>
    <LoadingState v-if="loading" :compact="!!data" label="Обновляем аналитику…"/>
    <div v-if="error && !demo" class="surface empty-block" role="alert">
      <p>{{ error }}</p>
      <RouterLink v-if="companyNeeded" class="button quiet" to="/profile">Профиль компании</RouterLink>
      <button v-else class="text-button" @click="load">Повторить</button>
    </div>
    <template v-if="data && portfolio">
      <div v-if="demo" class="notice">Демонстрационные данные вымышленной компании. Изменения в примере не влияют на ваш отчёт.</div>
      <section v-else-if="empty" class="welcome surface">
        <div>
          <h2>С чего начать автоматизацию?</h2>
          <p>Проведите аудит в базе знаний или пройдите диагностику. Здесь появятся направления с наибольшим резервом времени.</p>
        </div>
        <RouterLink class="button primary" to="/knowledge">К документам <AppIcon name="arrow" /></RouterLink>
      </section>

      <section class="period section-heading">
        <h2>Результаты за период</h2>
        <div class="switch" aria-label="Период отчёта" role="group">
          <button v-for="n in [3,6,12]" :key="n" :aria-pressed="period===n" @click="period=n">{{ n }} мес.</button>
        </div>
      </section>
      <div class="kpis">
        <article class="surface featured">
          <div><AppIcon name="ruble" /> Принятые работы</div>
          <strong :title="rub(summary.amount)">{{ amount(summary.amount) }}</strong>
          <small>Принято пилотов · {{ summary.accepted }}</small>
        </article>
        <article class="surface">
          <div><AppIcon name="briefcase" /> Новые запросы</div>
          <strong>{{ summary.requests }}</strong><small>Без отмен и черновиков</small>
        </article>
        <article class="surface">
          <div><AppIcon name="network" /> Запуски пилотов</div>
          <strong>{{ summary.pilots }}</strong><small>По дате запуска</small>
        </article>
        <article class="surface">
          <div><AppIcon name="flag" /> Достигнуто KPI</div>
          <strong>{{ summary.measured ? fmt(100*summary.achieved/summary.measured)+'%' : '—' }}</strong>
          <small>{{ summary.measured ? summary.achieved+' из '+summary.measured+' измеренных' : 'Нет измеренных целей' }}</small>
        </article>
      </div>

      <div class="two">
        <ManagementHistory :history="history" />
        <ManagementPortfolio :state="portfolio" />
      </div>
      <details class="notes">
        <summary>Как читать показатели</summary>
        <p>Период включает текущий неполный месяц и предыдущие календарные месяцы по UTC. Запросы учитываются по созданию, пилоты по запуску и приёмке. Учитываются проекты без отмен и черновиков. KPI сравниваются с целью по направлению роста или снижения для принятых пилотов.</p>
        <p>Портфель отражает текущее состояние за всё время. Бюджет до пилота суммирует верхние границы по открытым запросам без пилота. Суммы пилотов взяты из соглашений. В системе используется симуляция расчётов. Денежные итоги включают только рубли.</p>
      </details>
      <p v-if="summary.other_currency" class="notice">Принятых пилотов в другой валюте вне суммы в рублях · {{ summary.other_currency }}</p>

      <div class="two decisions">
        <section class="surface priority">
          <div class="section-heading">
            <h2>Приоритеты автоматизации</h2>
            <select v-if="priorities.length" v-model="sortBy" aria-label="Сортировка процессов">
              <option value="saved">По резерву</option><option value="hours">По нагрузке</option>
            </select>
          </div>
          <template v-if="priorities.length">
            <p v-if="capacity.length" class="capacity">Общий резерв <strong>{{ asHours(totalPotential) }}/мес.</strong></p>
            <p v-else>Добавьте объём, длительность и цель, чтобы сравнить потенциал процессов.</p>
            <small>Выберите процессы для прогноза. Нажмите на строку, чтобы увидеть расчёт и источник.</small>
            <div class="priorities" :class="{ scrollable: priorities.length > 7 }">
              <div v-for="(row,i) in priorities" :key="row.group" class="opportunity">
                <div class="entry">
                  <input v-model="included" type="checkbox" :value="row.key" :disabled="!row.saved" :aria-label="'В прогноз — ' + row.data.label" />
                  <button class="process" :aria-expanded="expanded === row.group" @click="expanded = expanded===row.group ? '' : row.group">
                    <span><b>{{ i+1 }}. {{ row.data.label }}</b><small>{{ row.data.signal }}</small></span>
                    <span class="meter"><i :style="{width: (row[sortBy] ?? 0) * 100 / peak + '%'}" /></span>
                    <b>{{ row[sortBy] ? asHours(row[sortBy]!) : 'Нет замера' }}</b>
                    <AppIcon :name="expanded === row.group ? 'close' : 'plus'" :size="16" />
                  </button>
                </div>
                <div v-if="expanded === row.group" class="evidence">
                  <label v-if="row.variants.length > 1">Замер для расчёта
                    <select :value="row.key" @change="changeSource(row, row.group, ($event.target as HTMLSelectElement).value)">
                      <option v-for="variant in row.variants" :key="variant.key" :value="variant.key">{{ displayDate(variant.measured_at) }} · {{ variant.title || variant.data.signal }} · {{ variant.data.location || 'Диагностика' }}</option>
                    </select>
                  </label>
                  <small>{{ row.title || row.data.label }} · {{ row.data.location || 'Диагностика' }} · {{ displayDate(row.measured_at) }}</small>
                  <b v-if="row.hours">{{ fmt(row.data.volume!) }} × {{ fmt(row.data.minutes!) }} мин ÷ 60 = {{ asHours(row.hours) }}/мес.</b>
                  <span v-if="row.saved">Цель {{ fmt(row.data.target!) }} мин на операцию. Резерв {{ asHours(row.saved) }}/мес.</span>
                  <span v-else>Недостаточно данных для оценки резерва. Проверьте объём за месяц, время на операцию и целевое время.</span>
                  <p v-if="row.data.action">{{ row.data.action }}</p>
                  <RouterLink v-if="!demo" class="text-button" :to="row.origin==='audit' ? {path:'/knowledge',query:{document:row.id}} : {path:'/diagnostics',query:{report:row.id}}">
                    {{ row.origin === 'audit' ? 'Открыть документ' : 'Открыть диагностику' }} <AppIcon name="arrow" />
                  </RouterLink>
                </div>
              </div>
            </div>
            <div class="choice">
              <small>В прогнозе · {{ included.length }} из {{ capacity.length }}</small>
              <button class="text-button" :disabled="!hours" @click="forecastPanel?.scrollIntoView({block:'start'})">К прогнозу · {{ asHours(hours) }} <AppIcon name="arrow" /></button>
            </div>
            <small>По умолчанию выбран последний замер каждого направления. Исключите пересекающиеся процессы, чтобы не учитывать время дважды.</small>
          </template>
          <div v-else class="empty-block">
            <AppIcon name="network" :size="28" />
            <p>Пока нет замеров. Запустите аудит затрат по документу или завершите диагностику.</p>
            <RouterLink class="button quiet" to="/knowledge">База знаний <AppIcon name="arrow" /></RouterLink>
          </div>
        </section>

        <section class="surface attention">
          <h2>Требуют внимания</h2>
          <div class="alerts">
            <span>На приёмке <b>{{ portfolio.pending }}</b></span>
            <span :class="{late:portfolio.overdue}">Просрочено <b>{{ portfolio.overdue }}</b></span>
          </div>
          <p v-if="!data.attention.length">Открытых проектов пока нет.</p>
          <component :is="demo ? 'div' : 'RouterLink'" v-for="task in data.attention" :key="task.id"
            :to="demo ? undefined : '/request/'+task.id" class="todo">
            <div><strong>{{ task.title }}</strong>
              <small>{{ taskStatus(task) }} <span v-if="task.deadline" :class="{late:overdue(task.deadline)}">· до {{ displayDate(task.deadline) }}</span></small>
            </div>
            <AppIcon v-if="!demo" name="arrow" :size="16"/>
          </component>
          <RouterLink v-if="!demo" class="text-button" to="/requests">Все запросы <AppIcon name="arrow" /></RouterLink>
        </section>
      </div>
      <div v-if="capacity.length" ref="forecastPanel" class="forecast-wrap">
        <EconomicsPanel v-if="hours" v-model="costs" :hours="hours" portfolio />
        <p v-else class="surface">Выберите хотя бы одно направление с резервом времени для расчёта прогноза.</p>
      </div>
    </template>
  </div>
</template>

<style scoped src="../design/management.css"></style>
