<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useWorkspaceStore } from '../stores/workspace'
import { auditDraft, estimate, type Audit } from '../services/audit'
import { rub } from '../services/economics'
import ProcessModel from './ProcessModel.vue'
import { templates, type Step } from '../services/processTemplates'
import { fitSteps } from '../services/processModel'
import { measurements } from '../services/sever'
import ModelTiming from './ModelTiming.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ report: Audit; documentTitle?: string }>()
const router = useRouter()
const workspace = useWorkspaceStore()
const rate = ref<number | ''>('')
const index = ref(0)
const item = computed(() => props.report.items[index.value])
const rows = computed(() => props.report.items.map(entry => estimate(entry, rate.value)))
const selected = computed(() => rows.value[index.value])
const longest = computed(() => Math.max(...rows.value.map(row => row?.saved ?? 0), 0))
const drafts = ref(props.report.items.map(auditDraft))
const editing = ref(false)
const modelDialog = ref<HTMLDialogElement>()
const plans = ref<Record<number, Step[]>>({})
const template = computed(() => {
  const measurement = measurements.find(m => m.label === item.value?.label)
  return measurement && templates[measurement.id]
})
function openModel() {
  const row = item.value
  if (!row?.minutes || !row.volume || !row.target) return
  const { minutes, volume, target } = row
  plans.value[index.value] ??= template.value
    ? fitSteps(template.value.steps, { minutes, volume, reduction: (minutes - target) * 100 / minutes })
    : [{ before: { title: row.label, role: 'Сотрудник', minutes },
         after: { title: row.label, role: 'Сотрудник', minutes: target } }]
  modelDialog.value?.showModal()
}
const activeChat = computed(() => workspace.chatAnswers.length || workspace.diagnosticCompleted)
const fmt = (n: number) => n.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
const hours = (n: number) => n > 0 && n < 0.01 ? 'менее 0,01 ч' : fmt(n) + ' ч'

function sendToChat() {
  const text = drafts.value[index.value]?.trim()
  if (!text || activeChat.value) return
  workspace.auditInput = text
  void router.push('/new-request')
}
function download() {
  const text = drafts.value[index.value]?.trim()
  if (!text) return
  const link = document.createElement('a')
  link.download = 'vector-task.txt'
  link.href = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}
</script>

<template>
  <article class="surface audit">
    <header class="section-heading">
      <h2>Аудит затрат</h2>
        <ModelTiming :result="report" />
      <RouterLink class="text-button" to="/management">К аналитике <AppIcon name="arrow" /></RouterLink>
      <small>Проверено фрагментов {{ report.total - report.blocked }} из {{ report.total }}</small>
    </header>
    <p v-if="report.blocked" class="warn">Защитный фильтр исключил часть текста из аудита.</p>
    <template v-if="item">
      <p>Потенциал высвобождения времени за месяц</p>
      <small v-if="report.found > report.items.length">Показано {{ report.items.length }} из {{ report.found }} находок.</small>
      <div class="ranking">
        <button v-for="(row, i) in report.items" :key="i" :aria-pressed="index === i"
          @click="index = i; editing = false">
          <span class="rank">{{ i + 1 }}</span>
          <span class="label">{{ row.label }}<small>{{ row.signal }}</small></span>
          <span class="track" aria-hidden="true"><i :style="{ width: longest ? (rows[i]?.saved ?? 0) * 100 / longest + '%' : 0 }" /></span>
          <b>{{ rows[i]?.saved ? hours(rows[i]!.saved!) : 'Нет оценки' }}</b>
        </button>
      </div>
      <section :key="index" class="details">
        <div class="section-heading">
          <h3>{{ item.label }}</h3>
          <small>{{ item.location }} · Фрагмент {{ item.source }}</small>
        </div>
        <blockquote>{{ item.quote }}</blockquote>
        <template v-if="selected">
          <div class="rate">
            <label>Стоимость часа, ₽
              <input v-model.number="rate" type="number" step="0.01" min="0.01" max="1000000" placeholder="Укажите ставку" />
            </label>
            <small v-if="rate !== '' && selected.cost === null" class="warn">Введите значение больше нуля до 1 000 000 ₽.</small>
            <small v-else><AppIcon name="lock" :size="15" /> Ставка остаётся в браузере</small>
          </div>
          <div class="metrics">
            <div>
              <span>Текущая нагрузка</span>
              <strong>{{ hours(selected.hours) }}</strong>
              <b v-if="selected.cost != null">{{ rub(selected.cost) }} / мес.</b>
              <small>{{ fmt(item.volume!) }} × {{ fmt(item.minutes!) }} мин ÷ 60</small>
            </div>
            <div v-if="selected.saved" class="potential">
              <span>Резерв времени</span>
              <strong>{{ hours(selected.saved) }}</strong>
              <b v-if="selected.potential != null">{{ rub(selected.potential) }} / мес.</b>
              <small>{{ fmt(item.volume!) }} × ({{ fmt(item.minutes!) }} − {{ fmt(item.target!) }}) мин ÷ 60</small>
            </div>
          </div>
          <small v-if="selected.saved">Резерв показывает стоимость времени при достижении цели. Фактическая экономия зависит от загрузки команды и затрат на внедрение.</small>
          <small v-else>В документе нет однозначной цели по времени. Оценена только текущая нагрузка.</small>
          <button v-if="selected.saved" class="button quiet" @click="openModel"><AppIcon name="grid" /> Смоделировать процесс</button>
          <dialog ref="modelDialog" aria-labelledby="audit-model">
            <div class="section-heading">
              <h2 id="audit-model">{{ item.label }} · Модель процесса</h2>
              <button type="button" class="icon-button" aria-label="Закрыть модель" @click="modelDialog?.close()"><AppIcon name="close" /></button>
            </div>
            <p>Из аудита взяты объём и общее время. {{ template ? 'Разбивка на этапы — пример по шаблону «Севера».' : 'Добавьте этапы и уточните роли.' }} Изменения не влияют на исходный аудит.</p>
            <ProcessModel v-if="plans[index] && item.volume" :key="index" :steps="plans[index]!" :volume="item.volume" :hourly="rate"
              :source="{ title: documentTitle || 'Документ аудита', location: item.location, text: item.quote }" @change="plans[index] = $event" />
          </dialog>
        </template>
        <p v-else>Для расчёта нужны объём за месяц и время на одну операцию. Измерьте их на сопоставимых задачах.</p>
        <div class="section-heading">
          <strong>Что проверить на пилоте</strong>
          <small class="badge">{{ item.provider === 'rules' ? 'По правилам' : item.provider === 'gigachat' ? 'Гипотеза GigaChat' : 'Гипотеза LLM' }}</small>
        </div>
        <p class="proposal">{{ item.action }}</p>
        <p>{{ item.check }}</p>
        <button v-if="!editing" class="button primary" @click="editing = true"><AppIcon name="briefcase" /> Подготовить задачу</button>
        <template v-else>
          <label>Черновик задачи<textarea v-model="drafts[index]" rows="7" maxlength="4000" /></label>
          <small>Проверьте формулировки и уберите частные данные. Черновик можно скачать или перенести в поле сообщения.</small>
          <div class="buttons">
            <button v-if="!activeChat" class="button primary" :disabled="!drafts[index]?.trim()" @click="sendToChat">В диагностику <AppIcon name="arrow" /></button>
            <button class="button quiet" :disabled="!drafts[index]?.trim()" @click="download"><AppIcon name="download" /> Скачать задачу</button>
          </div>
          <small v-if="activeChat">У вас уже есть открытый запрос. Скачайте черновик, чтобы использовать его позже.</small>
        </template>
      </section>
    </template>
    <template v-else>
      <h3>Недостаточно данных для аудита</h3>
      <p>Добавьте описание ручной операции, объём за месяц и время обработки. Отделяйте процессы пустой строкой.</p>
      <blockquote>Склад. Сверяем 1 200 позиций в месяц. Цель — снизить время с 8 до 3 минут.</blockquote>
    </template>
  </article>
</template>

<style scoped>
dialog { width:min(1220px,96vw); max-width:100%; max-height:94dvh; padding:clamp(12px,2vw,24px); border:0; border-radius:20px; color:var(--ink); background:var(--canvas) }
dialog::backdrop { background:#09163188; backdrop-filter:blur(4px) }
dialog p { margin:6px 0 16px }
.audit, .details, .ranking { display: grid; gap: 14px; grid-template-columns: minmax(0, 1fr) }
.audit p { font-size: .93rem }
.ranking { gap: 6px }
.ranking button { border-radius: 14px; padding: 11px 12px; display: grid; align-items: center; gap: 12px; grid-template-columns: auto minmax(100px, 1fr) minmax(70px, 1fr) 92px; border: 1px solid var(--line); text-align: left; font-size: .9rem }
.ranking button[aria-pressed=true] { border-color: var(--primary); background: #f1f6ff; color: var(--depth) }
.ranking button:hover { border-color: var(--electric) }
.rank { display: grid; place-items: center; width: 26px; height: 26px; background: var(--tint); color: var(--depth); border-radius: 9px; font-weight: 750 }
[aria-pressed=true] .rank { background: var(--primary); color: white }
.label { font-weight: 740 }
.label small { display: block }
.track { background: #dde6f5; height: 9px; border-radius: 20px; overflow: hidden }
.track i { display: block; height: 100%; background: linear-gradient(90deg, #244be8, #6794ff); border-radius: inherit }
.ranking b { text-align: right }
.details { border-top: 1px solid var(--line); padding-top: 20px; margin-top: 5px }
blockquote { border-left: 3px solid #83a6f2; font-size: .9rem; color: #384967; margin: 0; padding: 6px 14px }
.rate, .buttons { display: flex; flex-wrap: wrap; gap: 12px; align-items: center }
.rate { align-items: end }
.rate label { flex: 1 1 160px }
.rate small { margin-bottom: 12px }
.metrics { display: flex; gap: 10px; flex-wrap: wrap }
.metrics div { padding: 18px; border-radius: 16px; background: #f3f6fb; display: grid; gap: 6px; flex: 1 1 185px; align-content: start; font-size: .88rem }
.metrics .potential { background: #e8f8f2; color: #126147 }
.metrics strong { font-size: 1.65rem; line-height: 1.2; letter-spacing: -.04em }
.badge { color: var(--depth); background: var(--tint); padding: 5px 9px; border-radius: 10px }
.details .proposal { color: var(--ink) }
.details > button { justify-self: start }
.warn { color: var(--warning) }
@media (max-width: 720px) {
  .audit { padding: 16px }
  .ranking button { grid-template-columns: auto 1fr auto; gap: 8px; padding: 10px }
  .track { grid-row: 2; grid-column: 2 / -1; height: 6px }
  .rate small { margin: 0 }
}
</style>
