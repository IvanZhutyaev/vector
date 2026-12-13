<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import { apiRequest } from '../services/api'
import { format, type Scenario } from '../services/demo'
import type { Finding } from '../services/documentFacts'
import { contextText } from '../services/memory'

const emit = defineEmits<{ insert: [text: string] }>()
const dialog = ref<HTMLDialogElement>()
const busy = ref(false)
const warning = ref('')
const results = ref<Finding[]>([])
const total = ref(0)
const selected = ref(0)
const current = computed(() => results.value[selected.value])
const fileLabel = ref('')
let controller: AbortController | undefined
const messages: Record<string,string> = {
  size: 'Выберите непустой файл размером до 5 МБ.',
  headings: 'Проверьте заголовки первой строки по образцу ниже.',
  scan: 'Не нашли текстовый слой. Для скана сначала распознайте текст.',
  pages: 'В PDF должно быть не больше 30 страниц.',
}
function reset() {
  controller?.abort()
  controller = undefined
  busy.value = false
  warning.value = fileLabel.value = ''
  results.value = []
  selected.value = total.value = 0
}
onUnmounted(reset)

async function pick(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  input.value = ''
  reset()
  fileLabel.value = file.name
  const job = controller = new AbortController()
  busy.value = true
  const timer = setTimeout(() => {
    job.abort()
    if (controller === job) {
      warning.value = 'Разбор занял слишком много времени. Попробуйте файл поменьше.'
      busy.value = false
    }
  }, 25000)
  try {
    const [{ inspectDocument }, catalog] = await Promise.all([
      import('../services/documentReader'), apiRequest<Scenario[]>('/demo/scenarios').catch(() => []),
    ])
    if (job.signal.aborted) return
    const report = await inspectDocument(file, catalog, job.signal)
    if (job.signal.aborted) return
    total.value = report.total
    results.value = report.results
    if (!report.results.length) warning.value = 'Не удалось однозначно определить объём за месяц и время на операцию. Проверьте формат по образцу.'
  } catch (error) {
    if (!job.signal.aborted) warning.value = messages[(error as Error).message] || 'Не удалось прочитать файл. Проверьте формат, размер таблицы и защиту паролем.'
  } finally {
    clearTimeout(timer)
    if (controller === job) busy.value = false
  }
}
</script>
<template>
  <button type="button" class="text-button" @click="dialog?.showModal()"><AppIcon name="file" :size="16" /> Разобрать файл</button>
  <dialog ref="dialog" class="context-dialog" aria-label="Разбор документа" @close="reset">
    <header><h2>Разбор документа</h2><button class="icon-button" aria-label="Закрыть" @click="dialog?.close()"><AppIcon name="close"/></button></header>
    <p>Файл обрабатывается в браузере. В сообщение можно вставить сводку по одному процессу и отредактировать её перед отправкой.</p>
    <label class="picker">
      <input type="file" accept=".xlsx,.pdf" @change="pick" />
      <AppIcon name="file" :size="26" />
      {{ fileLabel || 'Выберите Excel или PDF' }}
      <small>{{ busy ? 'Ищу показатели…' : 'XLSX или PDF до 5 МБ · выбрать файл' }}</small>
    </label>
    <p v-if="warning" class="field-error" role="alert">{{ warning }}</p>
    <template v-if="current">
      <label>Распознано {{ results.length }} из {{ total }} · по убыванию нагрузки
        <select v-model.number="selected">
          <option v-for="({ source, facts }, i) in results" :key="source" :value="i">{{ source }} · {{ facts.label }} · {{ format(facts.hours!) }} ч/мес.</option>
        </select>
      </label>
      <div class="numbers">
        <div><small>Нагрузка в месяц</small><strong>{{ format(current.facts.hours!) }} ч</strong></div>
        <div><small>Можно освободить</small><strong>{{ current.facts.saved_hours != null ? format(current.facts.saved_hours) + ' ч' : 'Нет цели' }}</strong></div>
      </div>
      <p class="demo-note-box">{{ contextText(current.facts) }}</p>
      <p>{{ current.facts.advice }}</p>
      <button class="button primary" @click="emit('insert', contextText(current.facts)); dialog?.close()">Вставить сводку <AppIcon name="arrow" :size="18" /></button>
    </template>
    <details :open="!!warning">
      <summary>Как подготовить документ</summary>
      <p>Excel — первый лист, до 5 000 строк данных и 64 столбцов. В первой строке укажите заголовки из примера. Цель необязательна.</p>
      <div class="example">
        <b>Процесс</b><b>Операций в месяц</b><b>Время, мин</b><b>Цель, мин</b>
        <span>Склад</span><span>1200</span><span>8</span><span>3</span>
      </div>
      <p>PDF — до 30 страниц с текстом, один процесс на страницу. Пример — «Склад. 1200 операций в месяц. Снизить время с 8 до 3 минут».</p>
    </details>
  </dialog>
</template>
<style scoped>
.picker { position: relative; display: flex; flex-direction: column; align-items: center; padding: 18px; text-align: center; border: 1px dashed #88a6fd; border-radius: 16px; background: var(--tint); color: var(--depth); cursor: pointer }
.picker:focus-within { outline: 2px solid var(--primary) }
.picker input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer }
.numbers { display: flex; gap: 20px; margin-top: 16px }
.numbers strong { display: block; font-size: 1.4rem; letter-spacing: -.04em; color: var(--primary) }
details { margin-top: 16px; font-size: .88rem }
summary { color: var(--primary); cursor: pointer; font-weight: 720 }
.example { display: grid; grid-template-columns: 1fr 1.4fr 1fr 1fr; gap: 8px; padding: 10px; font-size: .76rem; background: var(--canvas); border-radius: 12px; margin-top: 8px }
</style>
