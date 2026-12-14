<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { format } from '../services/demo'
import { forecast, rub, type Costs } from '../services/economics'
import { analyze, copyStep, maxSteps, modelText, sides, validate } from '../services/processModel'
import type { Step } from '../services/processTemplates'
import AppIcon from './AppIcon.vue'

type Source = { title: string; location: string; text: string }
const props = defineProps<{
  steps: Step[]
  volume: number
  hourly: number | ''
  costs?: Costs
  source: Source
  evidence?: Source[]
}>()
const emit = defineEmits<{ change: [steps: Step[]] }>()
const names = { before: 'Сейчас', after: 'После внедрения' }
const stats = computed(() => analyze(props.steps, props.volume, props.hourly))
const projection = computed(() => props.costs && forecast(stats.value.saved, props.costs))
const selected = ref(stats.value.rows.findIndex(row => row.before === stats.value.longest))
const current = computed(() => props.steps[selected.value]!)
const metrics = computed(() => stats.value.rows[selected.value]!)
const original = computed(() => current.value.source ? props.evidence?.[current.value.source - 1] : undefined)
const editor = ref<HTMLDialogElement>()
const citations = ref<HTMLDialogElement>()
const adding = ref(false)
const draft = ref<Step>()
const error = ref('')
const inspector = ref<HTMLElement>()
const previous = ref<{ steps: Step[]; index: number }>()
const resources = computed(() => [original.value, props.source].filter((s): s is Source => !!s))
const limit = computed(() => props.costs ? 60 : 1440)
const signed = (n: number) => (n > 0 ? '+' : '') + format(n)

function select(index: number) {
  selected.value = index
  if ((inspector.value?.parentElement?.clientWidth ?? 0) <= 930) {
    inspector.value?.focus({ preventScroll: true })
    inspector.value?.scrollIntoView({ block: 'nearest' })
  }
}
function edit(add = false) {
  adding.value = add
  draft.value = add ? { before: { title: '', role: '', minutes: 0 }, after: { title: '', role: '', minutes: 0 } }
    : copyStep(current.value)
  error.value = ''
  nextTick(() => editor.value?.showModal())
}
function commit(steps: Step[], index: number) {
  error.value = validate(steps, limit.value)
  if (error.value) return
  previous.value = { steps: props.steps.map(copyStep), index: selected.value }
  selected.value = index
  emit('change', steps)
  editor.value?.close()
}
function save() {
  if (!draft.value) return
  const steps = props.steps.slice()
  const index = adding.value ? selected.value + 1 : selected.value
  steps.splice(index, adding.value ? 0 : 1, copyStep(draft.value))
  commit(steps, index)
}
function move(offset: number) {
  const steps = props.steps.slice()
  const index = selected.value + offset
  steps.splice(selected.value, 1)
  steps.splice(index, 0, current.value)
  commit(steps, index)
}
function remove() {
  const steps = props.steps.filter((_, i) => i !== selected.value)
  commit(steps, Math.min(selected.value, steps.length - 1))
}
function undo() {
  if (!previous.value) return
  selected.value = previous.value.index
  emit('change', previous.value.steps)
  previous.value = undefined
}
function download() {
  const link = document.createElement('a')
  link.download = 'vector-process.md'
  const text = modelText(props.steps, props.volume, props.hourly)
  link.href = URL.createObjectURL(new Blob([text], { type: 'text/markdown;charset=utf-8' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
</script>

<template>
  <div class="model">
    <div class="strip" aria-live="polite">
      <div><small>На операцию</small><strong>{{ format(stats.minutes) }} → {{ format(stats.target) }} мин</strong></div>
      <div><small>Резерв за месяц</small><strong>{{ format(stats.saved) }} ч</strong></div>
      <div><small>Стоимость резерва</small><strong>{{ stats.value === null ? 'Нет ставки' : rub(stats.value) }}</strong></div>
      <div v-if="costs"><small>Эффект за месяц</small><strong :class="{ loss: projection && projection.net < 0 }">{{ projection ? rub(projection.net) : 'Нет данных' }}</strong></div>
    </div>
    <div class="workbench">
      <section class="canvas" aria-label="Сравнение этапов">
        <div class="lane-head">
          <h2><i />Сейчас</h2><h2><i />После внедрения</h2>
        </div>
        <ol>
          <li v-for="(row, i) in steps" :key="i">
            <button type="button" class="pair" :aria-pressed="selected === i" @click="select(i)">
              <span v-for="key in sides" :key="key" class="node" :class="key">
                <span class="node-top">
                  <span class="operator"><AppIcon :name="row[key].minutes ? 'user' : 'network'" :size="15" />{{ row[key].role }}</span>
                  <b>{{ format(row[key].minutes) }} мин</b>
                </span>
                <strong>{{ row[key].title }}</strong>
                <span class="node-bottom">
                  <span v-if="key === 'before' && stats.rows[i]?.before === stats.longest" class="bottleneck">Узкое место</span>
                  <span v-else-if="key === 'after' && row[key].minutes === 0" class="automatic">Без ручного труда</span>
                  <span v-else>{{ format(stats.rows[i]![key]) }} ч/мес.</span>
                  <span v-if="stats.rows[i]!.costs[key] != null">{{ rub(stats.rows[i]!.costs[key]!) }}</span>
                </span>
                <span class="bar"><i :style="{width: Math.min(100, row[key].minutes / stats.minutes * 100) + '%'}" /></span>
              </span>
              <span class="bridge"><AppIcon name="arrow" :size="17" /></span>
            </button>
          </li>
        </ol>
        <div class="tools">
          <button type="button" class="text-button" :disabled="steps.length >= maxSteps" @click="edit(true)"><AppIcon name="plus" />Добавить этап</button>
          <button v-if="previous" type="button" class="text-button" @click="undo"><AppIcon name="reset" />Отменить</button>
          <button type="button" class="text-button" @click="download"><AppIcon name="download" />Скачать схему · MD</button>
        </div>
      </section>

      <aside ref="inspector" class="inspector" tabindex="-1" aria-label="Выбранный этап">
        <div class="section-heading">
          <span class="eyebrow">Этап {{ selected + 1 }} из {{ steps.length }}</span>
          <div class="reorder">
            <button type="button" class="icon-button" aria-label="Переместить выше" :disabled="selected === 0" @click="move(-1)"><AppIcon name="back" :size="18" /></button>
            <button type="button" class="icon-button" aria-label="Переместить ниже" :disabled="selected === steps.length - 1" @click="move(1)"><AppIcon name="arrow" :size="18" /></button>
          </div>
        </div>
        <h2>{{ current.before.title }}</h2>
        <p v-if="metrics.before === stats.longest">Самый долгий этап занимает {{ format(100 * current.before.minutes / stats.minutes) }}% рабочего времени.</p>
        <p v-else>Доля в текущей нагрузке — {{ format(100 * current.before.minutes / stats.minutes) }}%.</p>
        <div class="saving" :class="{ loss: metrics.saved < 0 }">
          <small>{{ metrics.saved < 0 ? 'Дополнительная нагрузка' : 'Резерв этапа за месяц' }}</small>
          <strong>{{ format(Math.abs(metrics.saved)) }} ч</strong>
          <span>{{ format(volume) }} × ({{ format(current.before.minutes) }} − {{ format(current.after.minutes) }}) ÷ 60 = {{ format(metrics.saved) }} ч</span>
          <span v-if="metrics.value !== null">{{ signed(metrics.saved) }} ч × {{ format(Number(hourly)) }} ₽/ч = {{ rub(metrics.value) }}</span>
        </div>
        <button v-if="metrics.saved < stats.best" type="button" class="text-button" @click="select(stats.rows.findIndex(row => row.saved === stats.best))">К наибольшему резерву <AppIcon name="arrow" /></button>
        <button type="button" class="button primary full" @click="edit()">Изменить этап <AppIcon name="sliders" /></button>
        <button type="button" class="text-button source" @click="citations?.showModal()"><AppIcon name="file" />Исходные замеры</button>
        <small v-if="projection && costs">В эффекте учтены {{ format(Number(costs.conversion)) }}% стоимости резерва и {{ rub(Number(costs.monthly)) }} сопровождения в месяц.</small>
        <small v-else-if="costs">Для прогноза заполните параметры во вкладке «Расчёт и ТЗ».</small>
        <small v-else-if="stats.value === null">Укажите стоимость часа в аудите, чтобы увидеть затраты по этапам.</small>
        <small v-else>Суммы показывают стоимость времени сотрудников за месяц.</small>
        <small>Нулевое время означает отсутствие ручной работы. {{ costs ? 'Изменения действуют до выхода из демо или перезагрузки.' : 'Изменения доступны до закрытия отчёта.' }}</small>
      </aside>
    </div>
    <dialog ref="editor" aria-labelledby="edit-title">
      <form v-if="draft" @submit.prevent="save">
        <div class="section-heading">
          <h2 id="edit-title">{{ adding ? 'Новый этап' : 'Этап ' + (selected + 1) }}</h2>
          <button type="button" class="icon-button" aria-label="Закрыть" @click="editor?.close()"><AppIcon name="close" /></button>
        </div>
        <div class="columns">
          <fieldset v-for="key in sides" :key="key">
            <legend>{{ names[key] }}</legend>
            <label>Действие<input v-model.trim="draft[key].title" maxlength="80" required /></label>
            <label>Исполнитель<input v-model.trim="draft[key].role" maxlength="50" required /></label>
            <label>Минут на операцию<input type="number" v-model.number="draft[key].minutes" :max="limit" min="0" step="any" required /></label>
          </fieldset>
        </div>
        <small>Укажите среднее время сотрудника на одну операцию. Для полностью автоматического шага введите 0.</small>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="tools">
          <button v-if="!adding && steps.length > 1" type="button" class="delete" @click="remove">Удалить этап</button>
          <button type="submit" class="button primary">Сохранить</button>
        </div>
      </form>
    </dialog>
    <dialog ref="citations" aria-labelledby="source-title">
      <div class="section-heading">
        <h2 id="source-title">Исходные замеры</h2>
        <button type="button" class="icon-button" aria-label="Закрыть" @click="citations?.close()"><AppIcon name="close" /></button>
      </div>
      <section v-for="doc in resources" :key="doc.title + doc.location" class="quote">
        <strong>{{ doc.title }} · {{ doc.location }}</strong>
        <blockquote>{{ doc.text }}</blockquote>
      </section>
      <p v-if="!original && evidence">Для добавленного этапа отдельного замера нет.</p>
      <small>В цитатах приведены исходные данные. Изменения в схеме и целевое время — предположения для проверки.</small>
    </dialog>
  </div>
</template>

<style scoped src="../design/process-model.css"></style>
