<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { platformApi, type ApiPilot, type ApiPilotEvent, type ApiKPIResult } from '../services/api'
import { assess, progress, timing, when } from '../services/implementation'
import { usePlatformStore } from '../stores/platform'
import { pilotEventText } from '../utils/labels'

const props = defineProps<{ pilot:ApiPilot; events:ApiPilotEvent[]; deadline?:string; executor:boolean }>()
const platform = usePlatformStore()
const now = ref(Date.now())
const timer = window.setInterval(() => { now.value = Date.now() }, 30000)
onUnmounted(() => window.clearInterval(timer))
const points = computed(() => progress(props.events))
const next = computed(() => points.value.find(p => !p.report))
const scored = computed(() => assess(props.pilot.kpi_snapshot, props.pilot.results))
const submitted = computed(() => ['SUBMITTED','ACCEPTED'].includes(props.pilot.status) ? props.pilot.submitted_at : undefined)
const pending = computed(() => props.pilot.nda_required && !props.pilot.nda_accepted)
const report = ref('')
const error = ref('')
const busy = ref(false)
function previous(e:ApiPilotEvent) { return e.details.results as ApiKPIResult[] | undefined }
async function send() {
  if (!next.value || busy.value || !report.value.trim()) return
  busy.value = true
  error.value = ''
  try {
    await platformApi.reportMilestone(props.pilot.id, next.value.position, report.value.trim())
    report.value = ''
    await platform.loadPilot(props.pilot.task_id)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось сохранить отчёт'
  } finally { busy.value = false }
}
</script>

<template>
  <div class="delivery">
    <div class="heading">
      <h3>Ход внедрения</h3>
      <strong v-if="points.length">Этапы {{ points.filter(p=>p.report).length }} из {{ points.length }}</strong>
    </div>
    <div class="track" v-if="points.length">
      <i v-for="p in points" :key="p.position" :class="{done:p.report}"></i>
    </div>
    <div v-for="p in points" :key="p.position" class="point">
      <div class="heading">
        <strong>{{ p.position }}. {{ p.title }}</strong>
        <small v-if="p.report || pilot.status!=='CANCELLED'" :class="{bad:Date.parse(p.due)<(p.report ? Date.parse(p.report.created_at) : now)}">{{ timing(p.due,p.report?.created_at,now) }}</small>
      </div>
      <span>План {{ when(p.due) }} <template v-if="p.report"> · Факт {{ when(p.report.created_at) }}</template></span>
      <p v-if="p.report">{{ p.report.details.note }}</p>
      <form v-else-if="executor && !pending && p===next && pilot.status==='ACTIVE'" @submit.prevent="send">
        <label>Результат этапа {{ p.position }}<textarea v-model="report" maxlength="1000" required rows="2" placeholder="Что готово и как это проверить" /></label>
        <p v-if="error" role="alert">{{ error }}</p>
        <button class="button outline" :disabled="busy || !report.trim()">Сдать этап</button>
      </form>
    </div>
    <div v-if="deadline" class="heading">
      <strong>Сдача до {{ when(deadline) }}</strong>
      <small v-if="pilot.status!=='CANCELLED'" :class="{bad:Date.parse(deadline)<(submitted?Date.parse(submitted):now)}">{{ timing(deadline, submitted ?? undefined, now) }}</small>
    </div>
    <p v-if="pending && pilot.status==='ACTIVE'" class="demo-note">До сдачи этапов и KPI обе стороны должны подтвердить NDA.</p>
    <div class="heading">
      <h3>{{ pilot.status==='REVISION_REQUESTED' ? 'KPI до доработки' : 'Критерии приёмки' }}</h3>
      <strong v-if="pilot.results?.length">Достигнуто {{ scored.filter(k=>k.met).length }} из {{ scored.length }}</strong>
    </div>
    <article v-for="k in scored" :key="k.name" class="metric">
      <div class="heading">
        <strong>{{ k.name }} · {{ k.unit }}</strong>
        <small v-if="k.actual!=null" :class="{bad:k.met===false}">{{ k.met==null?'Ручная проверка':k.met?'Цель достигнута':'Цель не достигнута' }}</small>
      </div>
      <dl>
        <div><dt>До</dt><dd>{{ k.baseline ?? '—' }}</dd></div>
        <div><dt>Цель</dt><dd>{{ k.sign }} {{ k.target ?? '—' }}</dd></div>
        <div><dt>Факт</dt><dd>{{ k.actual ?? '—' }}</dd></div>
        <div><dt>Изменение</dt><dd>{{ k.delta==null?'—':(k.delta>0?'+':'')+k.delta.toLocaleString('ru-RU',{maximumFractionDigits:6}) }}{{ k.delta!=null && k.unit==='%'?' п.п.':'' }}</dd></div>
      </dl>
      <p>{{ k.measurement_method }}</p>
      <p v-if="k.notes">Замер · {{ k.notes }}</p>
    </article>
    <p v-if="pilot.status==='SUBMITTED' && scored.some(k=>k.met===false)" class="bad">Есть невыполненные цели. Укажите причину и верните результат на доработку.</p>
    <p v-if="pilot.status==='SUBMITTED' && scored.some(k=>k.met==null)">Для показателя без направления укажите в комментарии, как вы проверили результат.</p>
    <details>
      <summary>История пилота · {{ events.length }}</summary>
      <ol>
        <li v-for="e in events" :key="e.id">
          <strong>{{ pilotEventText(e) }}</strong> · {{ when(e.created_at) }}
          <p v-if="e.details.note">{{ e.details.note }}</p>
          <p v-for="r in previous(e)" :key="r.name">{{ r.name }} · {{ r.actual_value }} {{ r.notes }}</p>
        </li>
      </ol>
    </details>
  </div>
</template>

<style scoped>
.delivery,.point,.metric,.point form,.point label { display:grid; gap:10px; min-width:0; overflow-wrap:anywhere }
.delivery { gap:16px; border-top:1px solid var(--line); padding-top:20px }
.heading,.track { display:flex; flex-wrap:wrap; justify-content:space-between; align-items:center; gap:8px }
.heading strong,small { color:#176045; font-variant-numeric:tabular-nums }
.track i { flex:1; height:7px; background:var(--line); border-radius:10px }
.track .done { background:#259d70 }
.point { padding-left:14px; border-left:2px solid var(--line) }
.point span,.metric p,li { font-size:.87rem; color:var(--muted) }
.point button { justify-self:start }
.metric { background:var(--canvas); padding:16px; border-radius:16px }
dl { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,105px),1fr)); gap:8px; margin:4px 0 }
dt { color:var(--muted); font-size:.8rem }
dd { font-weight:650; font-size:1.12rem; margin:3px 0; font-variant-numeric:tabular-nums }
.bad,[role=alert] { color:#aa4118 }
summary { cursor:pointer; font-weight:600 }
li { margin-top:12px }
</style>
