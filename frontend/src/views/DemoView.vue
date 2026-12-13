<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useWorkspaceStore } from '../stores/workspace'
import { apiRequest } from '../services/api'
import { brief, format, impact, type Scenario } from '../services/demo'
import EconomicsPanel from '../components/EconomicsPanel.vue'
import { demoCosts, economicsText } from '../services/economics'
import AppIcon from '../components/AppIcon.vue'
import '../design/demo.css'

const workspace = useWorkspaceStore()
const catalog = ref<Scenario[]>([])
const current = ref<Scenario>()
const step = ref(0)
const costs = ref(demoCosts())
const projection = computed(() => result.value ? economicsText(result.value.saved, costs.value) : '')
const titles = ['Расчёт эффекта', 'План пилота', 'Техзадание']
const failed = ref(false)
const result = computed(() => current.value && impact(current.value))
const fields = [
  { key: 'volume', label: 'за месяц', suffix: '', min: 10, max: 5000, step: 10 },
  { key: 'minutes', label: 'Время на операцию', suffix: ' мин', min: 1, max: 60, step: 1 },
  { key: 'reduction', label: 'Цель по сокращению времени', suffix: '%', min: 0, max: 100, step: 1 },
] as const
const panel = ref<HTMLElement>()

function choose(item: Scenario | undefined) {
  if (!item) return
  current.value = { ...item }
  costs.value = demoCosts()
  step.value = 0
}

async function load() {
  failed.value = false
  try {
    catalog.value = await apiRequest<Scenario[]>('/demo/scenarios')
    if (!catalog.value[0]) throw new Error('Empty catalog')
    choose(catalog.value[0])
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
  const url = URL.createObjectURL(new Blob([brief(current.value), extra], { type: 'text/markdown;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'vector-' + current.value.id + '.md'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

onMounted(load)
</script>

<template>
  <div class="showcase">
    <header class="showcase-nav">
      <RouterLink class="wordmark" to="/">вектор<span class="wordmark-period">.</span></RouterLink>
      <span class="showcase-label">Интерактивное демо</span>
      <nav v-if="!workspace.registered">
        <RouterLink to="/login" class="text-button">Войти</RouterLink>
        <RouterLink to="/register" class="button primary">Регистрация <AppIcon name="arrow" /></RouterLink>
      </nav>
      <RouterLink v-else to="/dashboard" class="button primary">В кабинет <AppIcon name="arrow" /></RouterLink>
    </header>
    <main>
      <section class="demo-banner">
        <div>
          <h1>Оцените эффект<br><span>автоматизации</span></h1>
          <p>Выберите процесс, настройте расчёт и получите ТЗ для пилота.</p>
        </div>
        <div class="demo-art" aria-hidden="true">
          <svg viewBox="0 0 600 300" fill="none">
            <g transform="rotate(-20 300 150)" stroke="white">
              <ellipse v-for="i in 8" :key="i" cx="300" cy="150" :rx="190+i*24" :ry="55+i*14" :opacity="1-i*.09" />
              <circle cx="62" cy="150" r="6" fill="#4367ff" />
              <circle cx="490" cy="81" r="7" fill="white" />
            </g>
          </svg>
          <img src="../assets/prism.webp" alt="" fetchpriority="high" />
        </div>
      </section>

      <section v-if="failed" class="surface empty-block" role="alert">
        <p>Примеры временно недоступны. Проверьте соединение и попробуйте ещё раз.</p>
        <button class="button primary" @click="load">Повторить</button>
      </section>
      <template v-else-if="current && result">
        <div class="demo-picker" role="group" aria-label="Бизнес-процесс">
          <button v-for="item in catalog" :key="item.id" :aria-pressed="current.id === item.id"
                  @click="current.id !== item.id && choose(item)">
            <AppIcon :name="item.id" /> {{ item.label }}
          </button>
        </div>

        <div ref="panel" class="demo-grid" tabindex="-1">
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
                          @click="choose(catalog.find(item => item.id === current?.id))"><AppIcon name="reset" :size="18" /></button>
                </div>
                <p>{{ current.problem }}</p>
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
                <ol class="demo-plan">
                  <li v-for="action in current.steps" :key="action">{{ action }}</li>
                </ol>
                <div class="demo-note-box"><b>Риск пилота</b> {{ current.risk }} {{ current.safeguard }}</div>
              </template>

              <template v-else>
                <h2>{{ current.title }}</h2>
                <p>{{ current.solution }}</p>
                <div class="tag-row"><span v-for="skill in current.skills" :key="skill">{{ skill }}</span></div>
                <h3>Критерии приёмки</h3>
                <div class="demo-criterion">
                  <AppIcon name="clock" /> <span>{{ current.metric }}</span>
                  <b>{{ current.minutes }} → {{ format(result.target) }} мин</b>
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
                <button class="button primary" @click="printBrief">Печать / PDF</button>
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
              <span>−{{ current.reduction }}%</span>
            </div>
            <details>
              <summary>Как посчитано</summary>
              <p>{{ format(current.volume) }} операций × {{ current.minutes }} мин ÷ 60 × {{ current.reduction }}% = {{ format(result.saved) }} ч.</p>
            </details>
            <p>Это прогноз для выбранных условий. Фактический эффект покажет пилот.</p>
            <button type="button" class="to-economics" @click="showEconomics">Рассчитать ROI и окупаемость <AppIcon name="arrow" :size="16" /></button>
          </aside>
        </div>
        <EconomicsPanel v-model="costs" :hours="result.saved" />
        <article class="print-brief">
          <div class="print-head"><b class="wordmark">вектор<span class="wordmark-period">.</span></b>Демонстрационное ТЗ · {{ current.label }}</div>
          <h1>{{ current.title }}</h1>
          <p>{{ current.problem }}</p>
          <div class="print-numbers">
            <div>Сейчас за месяц<strong>{{ format(result.before) }} ч</strong></div>
            <div>Цель за месяц<strong>{{ format(result.after) }} ч</strong></div>
            <div>Можно освободить<strong>{{ format(result.saved) }} ч</strong></div>
          </div>
          <p>{{ format(current.volume) }} операций × {{ current.minutes }} мин ÷ 60 × {{ current.reduction }}% = {{ format(result.saved) }} ч в месяц.</p>
          <template v-if="projection"><h2>Экономика внедрения · пример</h2><p>{{ projection }}</p></template>
          <h2>Предлагаемое решение</h2>
          <p>{{ current.solution }}</p>
          <h2>План пилота</h2>
          <ol><li v-for="action in current.steps" :key="action">{{ action }}</li></ol>
          <h2>Критерии приёмки</h2>
          <p>{{ current.metric }} — с {{ current.minutes }} до {{ format(result.target) }} мин. Сравнить среднее время на сопоставимых выборках. Доля ошибок не должна вырасти.</p>
          <h2>Риск и контроль</h2><p>{{ current.risk }} {{ current.safeguard }}</p>
          <h2>Навыки исполнителя</h2><p>{{ current.skills.join(', ') }}</p>
          <small>Значения рассчитаны по выбранным параметрам. Фактический результат нужно проверить в пилоте.</small>
        </article>
        <footer>
          <div><h2>Хотите разобрать свою задачу?</h2><p>Опишите процесс и получите черновик запроса для специалистов.</p></div>
          <RouterLink class="button dark" :to="workspace.registered ? (workspace.profile.role === 'developer' ? '/opportunities' : '/new-request') : '/register'">
            {{ workspace.registered && workspace.profile.role === 'developer' ? 'К возможностям' : 'Начать диагностику' }} <AppIcon name="arrow" />
          </RouterLink>
        </footer>
      </template>
      <div v-else class="surface empty-block" role="status">Загружаем сценарии…</div>
    </main>
  </div>
</template>
