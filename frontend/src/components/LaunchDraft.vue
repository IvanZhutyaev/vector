<script setup lang="ts">
import { ref, watch } from 'vue'
import { ApiError, platformApi, type ApiTask } from '../services/api'
import { localInput } from '../services/implementation'
import { useWorkspaceStore } from '../stores/workspace'

const props = defineProps<{ id:string }>()
const emit = defineEmits<{ published:[] }>()
const workspace = useWorkspaceStore()
const draft = ref<ApiTask>()
const busy = ref(false)
const error = ref('')
const confirmed = ref(false)
function metric(name='', unit='') {
  return { name, unit, baseline:'' as number|'', target:'' as number|'', direction:'decrease', measurement_method:'' }
}
const form = ref({ title:'', description:'', skills:'', budget:'' as number|'', deadline:'', kpis:[metric()] })
watch(form, () => {confirmed.value=false}, {deep:true})

async function open() {
  error.value=''
  busy.value=true
  try {
    const task = await platformApi.getTask(props.id)
    if (task.status!=='DRAFT') throw new Error('Статус изменился. Обновите карточку.')
    draft.value=task
    form.value={
      title:task.title, description:task.description, skills:task.required_skills.join(', '),
      budget:task.budget_max ?? '', deadline:localInput(task.deadline),
      kpis: task.kpi_data.length ? task.kpi_data.map(k => ({...metric(),...k})) :
        [metric('Время на операцию','мин'),metric('Доля ошибок','%')],
    }
  } catch (e) { error.value=e instanceof Error?e.message:'Не удалось открыть задачу' }
  finally {busy.value=false}
}
async function launch() {
  if (!draft.value || !confirmed.value || busy.value) return
  const f=form.value
  error.value=''
  if (f.kpis.some(k => k.baseline==='' || k.target==='' || (k.direction==='increase'? k.target<=k.baseline : k.target>=k.baseline))) {
    error.value='Проверьте направление и цель каждого показателя.'
    return
  }
  if (!confirm('Опубликовать задачу для пользователей платформы и запустить подбор исполнителей?')) return
  busy.value=true
  try {
    const task=await platformApi.launchDraft(props.id,{
      updated_at:draft.value.updated_at, confirmed:true, title:f.title, description:f.description,
      required_skills:f.skills.split(',').map(s=>s.trim()).filter(Boolean),
      budget_max:f.budget, deadline:new Date(f.deadline).toISOString(), kpi_data:f.kpis,
    })
    try {
      await platformApi.matchTask(task.id)
      workspace.notify('Задача опубликована. Подбор завершён.')
    } catch { workspace.notify('Задача опубликована. Автоподбор недоступен, исполнители могут откликнуться сами.') }
    emit('published')
  } catch (e) {
    error.value=e instanceof ApiError && e.status===409 ? 'Черновик изменился. Закройте форму и проверьте новую версию.' :
      e instanceof Error ? e.message : 'Не удалось опубликовать'
    confirmed.value=false
  } finally {busy.value=false}
}
</script>

<template>
  <button v-if="!draft" class="button primary" :disabled="busy" @click="open">Подготовить публикацию</button>
  <form v-else class="brief" :inert="busy" @submit.prevent="launch">
    <h3>Публичная часть задачи</h3>
    <p>Проверьте текст и удалите конфиденциальные сведения. Исходный документ останется закрытым.</p>
    <label>Название<input v-model.trim="form.title" maxlength="200" required></label>
    <label>Описание<textarea v-model.trim="form.description" rows="8" required /></label>
    <label>Навыки через запятую<input v-model="form.skills" required></label>
    <div class="fields">
      <label>Бюджет до, {{ draft.currency }}<input v-model.number="form.budget" type="number" step="0.01" :min="draft.budget_min || 0.01" required></label>
      <label>Крайний срок<input v-model="form.deadline" type="datetime-local" :min="localInput(new Date().toISOString())" required></label>
    </div>
    <h3>Как примем работу</h3>
    <div v-for="(k,i) in form.kpis" :key="i" class="metric">
      <div class="fields">
        <label>Показатель {{ i+1 }}<input v-model.trim="k.name" required></label>
        <label>Единица<input v-model.trim="k.unit" required></label>
        <label>Направление<select v-model="k.direction" required><option value="decrease">Снижение</option><option value="increase">Рост</option></select></label>
        <label>До<input v-model.number="k.baseline" type="number" step="any" required></label>
        <label>Цель<input v-model.number="k.target" type="number" step="any" required></label>
      </div>
      <label>Как измерим<input v-model.trim="k.measurement_method" required></label>
      <button v-if="form.kpis.length>1" type="button" class="text-button" @click="form.kpis.splice(i,1)">Убрать показатель</button>
    </div>
    <button v-if="form.kpis.length<50" type="button" class="text-button" @click="form.kpis.push(metric())">+ Добавить показатель</button>
    <label class="check-line"><input v-model="confirmed" type="checkbox">Проверил текст и условия, разрешаю публикацию</label>
    <div class="form-actions">
      <button type="button" class="button quiet" @click="draft=undefined; error=''">Закрыть без изменений</button>
      <button class="button primary" :disabled="busy || !confirmed">{{ busy?'Публикуем…':'Опубликовать и подобрать' }}</button>
    </div>
  </form>
  <p v-if="error" role="alert">{{ error }}</p>
</template>
<style scoped>
.brief,.metric,.fields,.brief label:not(.check-line) { display:grid; gap:12px; grid-template-columns:minmax(0,1fr) }
.fields { grid-template-columns:repeat(auto-fit,minmax(min(100%,160px),1fr)) }
.metric { background:var(--canvas); padding:16px; border-radius:16px }
.brief label:not(.check-line) { gap:6px; min-width:0 }
[role=alert] { color:#983315 }
</style>
