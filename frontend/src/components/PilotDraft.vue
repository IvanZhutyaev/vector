<script setup lang="ts">
import { reactive, ref } from 'vue'
import { platformApi } from '../services/api'
import { draftFields, type ProcessSource } from '../services/decision'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ source: ProcessSource }>()
const dialog = ref<HTMLDialogElement>()
const draft = reactive(draftFields(props.source))
const confirmed = ref(false)
const busy = ref(false)
const error = ref('')
const id = ref('')
function open() {
  confirmed.value = false
  error.value = ''
  dialog.value?.showModal()
}
async function save() {
  const { decision, position } = props.source
  if (busy.value || !confirmed.value || id.value) return
  const required_skills = draft.skills.split(',').map(s=>s.trim()).filter(Boolean)
  if (!draft.title.trim() || !draft.description.trim() || !required_skills.length || required_skills.length > 50) {
    error.value = 'Заполните название, описание и от 1 до 50 навыков.'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const task = await platformApi.createTask({
      title: draft.title.trim(), description: draft.description.trim(), required_skills,
      category: 'Автоматизация процессов', currency: 'RUB',
      copilot: { document_id: props.source.id, position, version: decision.version, revision: decision.revision, confirmed: confirmed.value },
    })
    id.value = task.id
    dialog.value?.close()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось создать черновик. Проверьте раздел «Запросы».'
    confirmed.value = false
  } finally { busy.value = false }
}
</script>

<template>
  <RouterLink v-if="id" class="button quiet" :to="'/request/'+id">Открыть черновик <AppIcon name="arrow" /></RouterLink>
  <button v-else class="button primary" @click="open"><AppIcon name="plus" /> Подготовить задачу</button>
  <dialog ref="dialog" aria-label="Черновик пилота" @cancel="busy && $event.preventDefault()">
    <form @submit.prevent="save">
      <small>{{ source.decision.plan.name }} · Модель {{ source.decision.revision }}</small>
      <h2>Черновик пилота</h2>
      <p>Проверьте формулировки и уберите лишние данные. Сохранённая копия останется в «Запросах» даже при удалении документа. Исполнители её не увидят.</p>
      <fieldset :disabled="busy" @input="confirmed=false">
        <label>Название задачи<input v-model="draft.title" maxlength="200" required /></label>
        <label>Описание и критерии приёмки<textarea v-model="draft.description" rows="9" maxlength="12000" required /></label>
        <label>Навыки через запятую<input v-model="draft.skills" maxlength="500" required /></label>
      </fieldset>
      <label class="check-line"><input v-model="confirmed" :disabled="busy" type="checkbox" />Подтверждаю сохранение без публикации</label>
      <p v-if="error" role="alert" class="field-error">{{ error }}</p>
      <div class="form-actions">
        <button type="button" class="button outline" :disabled="busy" @click="dialog?.close()">Отмена</button>
        <button type="submit" class="button primary" :disabled="busy || !confirmed">{{ busy ? 'Сохраняем…' : 'Сохранить черновик' }}</button>
      </div>
    </form>
  </dialog>
</template>

<style scoped>
dialog { margin:auto; padding:clamp(16px,3vw,28px); border:0; border-radius:20px; color:var(--ink); width:min(660px,94vw); max-height:94dvh; overscroll-behavior:contain }
dialog::backdrop { background:#0916319e; backdrop-filter:blur(4px) }
form,fieldset { display:grid; grid-template-columns:minmax(0,1fr); gap:12px }
fieldset { min-width:0; padding:0; margin:0; border:none }
p,textarea { font-size:.88rem; line-height:1.55 }
</style>
