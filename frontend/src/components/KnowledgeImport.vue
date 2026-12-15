<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { apiRequest, ApiError } from '../services/api'
import { readKnowledgeFile, type DocumentPart } from '../services/documentReader'
import AppIcon from './AppIcon.vue'
import type { KnowledgeDocument } from '../services/knowledge'

const emit = defineEmits<{ saved: [doc: KnowledgeDocument] }>()
const dialog = ref<HTMLDialogElement>()
const title = ref('')
const previous = ref<KnowledgeDocument>()
const draft = ref('')
const pages = ref<DocumentPart[]>([])
const error = ref('')
const busy = ref(false)
const reading = ref(false)
const file = ref<HTMLInputElement>()
let reader: AbortController | undefined
const parts = computed(() => pages.value.length ? pages.value : draft.value.trim().split(/\n\s*\n/).filter(Boolean)
  .map((text, i) => ({ location: 'Раздел ' + (i + 1), text })))
const size = computed(() => parts.value.reduce((sum, p) => sum + p.text.length, 0))

function reset() {
  reader?.abort()
  reader = undefined
  title.value = draft.value = error.value = ''
  pages.value = []
  reading.value = false
  if (file.value) file.value.value = ''
}
onUnmounted(reset)
function open(sample?: { title: string; text: string }) {
  reset()
  previous.value = undefined
  if (sample) {
    title.value = sample.title
    draft.value = sample.text
  }
  dialog.value?.showModal()
}
function replace(doc: KnowledgeDocument) {
  open()
  previous.value = doc
  title.value = doc.title
}
defineExpose({ open, replace })
async function loadFile() {
  const input = file.value?.files?.[0]
  if (!input) return
  const controller = new AbortController()
  reader = controller
  error.value = ''
  reading.value = true
  const timeout = setTimeout(() => controller.abort(), 120000)
  try {
    const data = await readKnowledgeFile(input, controller.signal)
    controller.signal.throwIfAborted()
    pages.value = data
    title.value = previous.value?.title ?? input.name.slice(0, 160)
  } catch (e) {
    const messages: Record<string, string> = {
      scan: 'Не удалось распознать текст. Проверьте качество скана.',
      scans: 'За один раз можно распознать до 5 страниц без текста.',
      csv: 'Проверьте заголовки и разделители CSV.', timeout: 'Распознавание заняло больше двух минут.',
      size: 'Выберите непустой файл размером до 5 МБ.', pages: 'В PDF должно быть до 30 страниц.',
      empty: 'Текст не найден. Проверьте содержимое файла.', limit: 'Разделите файл на части до 100 000 символов и 160 фрагментов.',
    }
    if (reader === controller) error.value = messages[controller.signal.aborted ? 'timeout' : (e as Error).message] || 'Не удалось прочитать файл. Проверьте формат и кодировку.'
  } finally {
    clearTimeout(timeout)
    if (reader === controller) {
      reading.value = false
      if (file.value) file.value.value = ''
    }
  }
}
async function save() {
  busy.value = true
  error.value = ''
  try {
    const old = previous.value
    const doc = await apiRequest<KnowledgeDocument>(old ? '/knowledge/' + old.id + '/replace' : '/knowledge', {
      method: 'POST', body: JSON.stringify({ version: old?.version, title: title.value, parts: parts.value }),
    }, 120000)
    emit('saved', doc)
    dialog.value?.close()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось добавить документ. Проверьте соединение.'
  } finally { busy.value = false }
}
</script>

<template>
  <dialog ref="dialog" aria-labelledby="import-title" @close="reset" @cancel="busy && $event.preventDefault()">
    <form @submit.prevent="save">
      <div class="section-heading">
        <h2 id="import-title">{{ previous ? 'Новая версия документа' : 'Добавить документ' }}</h2>
        <button type="button" class="icon-button" aria-label="Закрыть" :disabled="busy" @click="dialog?.close()"><AppIcon name="close" /></button>
      </div>
      <p v-if="previous">Текущий текст «{{ previous.title }}», результаты аудита и история моделей процессов будут удалены после сохранения. Восстановить версию {{ previous.version }} нельзя.</p>
      <input ref="file" type="file" hidden accept=".txt,.md,.pdf,.xlsx,.csv,.docx" @change="loadFile" />
      <button type="button" class="upload" :disabled="busy || reading" @click="file?.click()">
        <AppIcon name="documents" :size="26" />
        <b>{{ reading ? 'Читаем файл…' : pages.length ? 'Выбрать другой файл' : 'Выбрать файл' }}</b>
        <small>До 5 МБ · PDF до 30 стр. (до 5 сканов на русском), DOCX, первый лист XLSX, CSV, TXT и MD в UTF-8</small>
      </button>
      <label>Название<input v-model.trim="title" maxlength="160" required placeholder="Регламент отдела продаж" :disabled="busy || reading" /></label>
      <template v-if="pages.length">
        <div class="section-heading"><b>Текст для индексации</b><button type="button" class="text-button" :disabled="busy || reading" @click="reset">Убрать файл</button></div>
        <small v-if="pages.some(p => p.location.endsWith('OCR'))">Текст скана распознан в браузере. Перед сохранением проверьте цифры и исправьте ошибки.</small>
        <div class="preview"><section v-for="part in pages" :key="part.location"><b>{{ part.location }}</b><textarea v-if="part.location.endsWith('OCR')" v-model="part.text" :aria-label="part.location" :disabled="busy || reading" required rows="6" /><p v-else>{{ part.text }}</p></section></div>
      </template>
      <label v-else>Текст документа<textarea v-model="draft" rows="8" maxlength="100000" required :disabled="busy || reading" placeholder="Вставьте текст или выберите файл. Разделы отделите пустой строкой." /></label>
      <small>{{ size.toLocaleString('ru') }} / 100 000 символов</small>
      <p class="notice"><AppIcon name="lock" :size="16" /> Файл остаётся в браузере. Название и извлечённый текст сохраняются на сервере. При анализе вопрос и фрагменты могут передаваться провайдеру ИИ. Уберите конфиденциальные данные.</p>
      <p v-if="error" role="alert">{{ error }}</p>
      <button type="submit" class="button primary" :disabled="busy || reading || !size || size > 100000 || !title">{{ busy ? 'Индексируем документ…' : previous ? 'Заменить и переиндексировать' : 'Сохранить в базе' }}</button>
    </form>
  </dialog>
</template>

<style scoped>
dialog { color: inherit; border: 0; width: min(94vw,610px); max-width: 100%; max-height: 92dvh; padding: 0; border-radius: 24px; box-shadow: var(--float) }
dialog::backdrop { background: #0c193971; backdrop-filter: blur(5px) }
form { display: grid; gap: 14px; padding: var(--panel); grid-template-columns: minmax(0,1fr) }
.upload { border: 1px dashed #7ca0ee; padding: 16px; border-radius: 16px; background: #f5f8ff; color: var(--primary); display: grid; gap: 4px; justify-items: center }
.preview { overflow: auto; max-height: 27vh; padding: 14px; border: 1px solid var(--line); border-radius: 12px; font-size: .88rem; white-space: pre-wrap }
.preview section + section { margin-top: 16px }
.notice { font-size: .83rem }
[role=alert] { color: var(--danger) }
input[hidden] { display: none }
</style>
