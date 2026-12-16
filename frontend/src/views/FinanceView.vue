<script setup lang="ts">
import PitchReset from '../components/PitchReset.vue'
import ReportExport from '../components/ReportExport.vue'
import { useWorkspaceStore } from '../stores/workspace'
import { financeReport } from '../services/reports/model'
import LoadingState from '../components/LoadingState.vue'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onBeforeRouteLeave, useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import FinanceChart from '../components/FinanceChart.vue'
import ActualLedger from '../components/ActualLedger.vue'
import { apiRequest } from '../services/api'
import { rub } from '../services/economics'
import { fmt, type CompanyReport } from '../services/management'
import { managementDemo } from '../services/managementDemo'
import { actualRows, cents, complete, exportFinance, keyOf, money, pick, portfolio, reconcile, scenarios,
  settingsOK, sourceProjects, type Actual, type Baseline, type Candidate, type PlanSummary, type SavedPlan } from '../services/finance'

const route=useRoute()
const portable = import.meta.env.VITE_PITCH === '1'
const demo=portable || route.path==='/demo/finance'
const path='/management/finance'
const company=ref('')
const loading=ref(true)
const busy=ref(false)
const error=ref('')
const message=ref('')
const notice=ref('')
const plans=ref<PlanSummary[]>([])
const saved=ref<SavedPlan>()
const ledger=ref<Actual[]>([])
const rows=ref<Candidate[]>([])
const selected=ref<number[]>([])
const open=ref(-1)
const dirty=ref(false)
const now=new Date().toISOString().slice(0,7)
const draft=ref<Baseline>({title:'Портфель автоматизации',start:now,budget:demo?250000:'',rate:15,spread:20,projects:[]})
const model=computed(()=>saved.value?.baseline ?? draft.value)
const projects=computed(()=>saved.value?.baseline.projects ?? selected.value.map(i=>rows.value[i]!))
const result=computed(()=>portfolio(projects.value,model.value))
const chart=computed(()=>result.value ? scenarios.map((_,i)=>portfolio(projects.value,model.value,i)!) : [])
const values=computed(()=>rows.value.map(p=>portfolio([p],draft.value)))
const changed=computed(()=>!!saved.value && JSON.stringify(ledger.value)!==JSON.stringify(actualRows(saved.value.actuals)))
const spent=computed(()=>projects.value.reduce((n,p)=>n+(money(p.upfront)?cents(p.upfront):0),0))
const remaining=computed(()=>money(model.value.budget)?(cents(model.value.budget)-spent.value)/100:null)
const incomplete=computed(()=>rows.value.filter(p=>!complete(p)).length)
const canSave=computed(()=>result.value && settingsOK(model.value) && remaining.value!==null && remaining.value>=0 &&
  projects.value.length<=300 && model.value.title.trim() && /^\d{4}-(0[1-9]|1[0-2])$/.test(model.value.start) &&
  model.value.start>='1900-01' && model.value.start<='9998-12')
const fields=[
  {key:'hours',title:'Резерв, ч/мес.',max:1e6}, {key:'hourly',title:'Ставка, ₽/ч',max:1e6},
  {key:'conversion',title:'Доля экономии, %',max:100}, {key:'upfront',title:'Внедрение, ₽',max:1e10},
  {key:'monthly',title:'Поддержка, ₽/мес.',max:1e10},
] as const
const manual='Введено вручную'
function adjusted(){
  notice.value=''
  dirty.value=true
}
function add(){
  adjusted()
  open.value=rows.value.length
  rows.value.push({name:'',source:manual,hours:'',hourly:'',conversion:'',upfront:'',monthly:''})
}
function toggle(i:number){
  adjusted()
  const remove=selected.value.includes(i)
  selected.value=selected.value.filter(j=>keyOf(rows.value[j]!.name)!==keyOf(rows.value[i]!.name) && j!==i)
  if(!remove) selected.value.push(i)
}
function optimize(){
  const best=pick(rows.value,draft.value)
  if(!best) return
  selected.value=best.indices
  dirty.value=true
  const names=best.indices.slice(0,4).map(i=>'«'+rows.value[i]!.name+'»').join(', ')
  const extra=best.indices.length>4 ? ' и ещё '+(best.indices.length-4) : ''
  notice.value=!best.indices.length ? 'Нет проектов с положительным NPV в заданном бюджете. Проверьте незаполненные поля.' :
    best.exact ? names+extra+' — наибольший базовый NPV в рамках бюджета.' : 'Приближённый подбор из-за большого числа комбинаций. Бюджет соблюдён.'
}
function blankLedger(plan:SavedPlan){
  saved.value=plan
  ledger.value=actualRows(plan.actuals)
}
function canLeave(){
  return !busy.value && (demo || !(changed.value || dirty.value) || confirm('Выйти без сохранения изменений?'))
}
onBeforeRouteLeave(canLeave)
function warn(e:BeforeUnloadEvent){
  if(!demo && (dirty.value || changed.value || busy.value)){e.preventDefault();e.returnValue=true}
}
onMounted(()=>{window.addEventListener('beforeunload',warn);void load()})
onUnmounted(()=>window.removeEventListener('beforeunload',warn))
async function load(){
  loading.value=true
  error.value=''
  try{
    if(demo){
      const report=managementDemo()
      company.value=report.company
      rows.value=sourceProjects([],report.opportunities).map((p,i)=>({
        ...p,hourly:900,conversion:50,upfront:[180000,60000,70000,60000][i]??'',monthly:[14000,4000,5000,6000][i]??'',
      }))
      optimize()
      dirty.value=false
    }else{
      const [report,data]=await Promise.all([apiRequest<CompanyReport>('/management'),apiRequest<{models:Candidate[];plans:PlanSummary[]}>(path)])
      company.value=report.company
      rows.value=sourceProjects(data.models,report.opportunities)
      plans.value=data.plans
      const focus=rows.value.findIndex(p=>p.document && p.document===route.query.document && p.position===Number(route.query.position))
      if(focus>=0){open.value=focus;selected.value=[focus]}
      if(!rows.value.length){add();dirty.value=false}
    }
  }catch(e){error.value=e instanceof Error?e.message:'Не удалось загрузить финансовые данные.'}
  finally{loading.value=false}
}

async function action(work:()=>Promise<void>){
  if(busy.value) return
  busy.value=true
  error.value=message.value=''
  try{await work()}
  catch(e){error.value=e instanceof Error?e.message:'Не удалось обновить данные.'}
  finally{busy.value=false}
}
function backToDraft(){
  if (changed.value && !demo && !confirm('Выйти без сохранения факта?')) return
  saved.value=undefined
  message.value=error.value=''
}
function switchPlan(e:Event){
  const element=e.target as HTMLSelectElement
  const id=element.value
  element.value=saved.value?.id ?? ''
  if(changed.value && !confirm('Закрыть план без сохранения факта?')) return
  if(!id){saved.value=undefined;error.value=message.value='';return}
  void action(async()=>blankLedger(await apiRequest<SavedPlan>(path+'/'+id)))
}
function snapshot():Baseline{
  return {...model.value,projects:projects.value.map(({name,source,hours,hourly,conversion,monthly,upfront})=>
    ({name:name.trim(),source,hours,hourly,conversion,monthly,upfront}))}
}
function confirmPlan(){
  if(!canSave.value||saved.value) return
  const baseline=snapshot()
  if(demo){
    blankLedger({id:'demo',revision:1,baseline,created_at:new Date().toISOString(),actuals:[
      {month:0,benefit:0,cost:255000},{month:1,benefit:52000,cost:19000},{month:2,benefit:59000,cost:21000}]})
    message.value='Пример факта за два месяца. Все суммы учебные.'
    return
  }
  if(!confirm('Зафиксировать выбранные проекты и параметры как самостоятельный план компании? После изменения или удаления источников эта копия сохранится.')) return
  void action(async()=>{
    const plan=await apiRequest<SavedPlan>(path,{method:'POST',body:JSON.stringify(baseline)})
    plans.value.unshift({id:plan.id,created_at:plan.created_at,title:plan.baseline.title})
    blankLedger(plan)
    dirty.value=false
    message.value='План зафиксирован. Теперь можно вносить фактические суммы.'
  })
}
function saveActuals(){
  if(demo||!saved.value||!result.value||model.value.rate===''||!changed.value) return
  const current=saved.value
  const rec=reconcile(result.value,model.value.rate,ledger.value)
  if(rec.invalid || !confirm('Сохранить фактические суммы по этому плану? Полностью очищенные периоды будут удалены из учёта.'))return
  void action(async()=>{
    const plan=await apiRequest<SavedPlan>(path+'/'+current.id,{method:'PUT',body:JSON.stringify({revision:current.revision,actuals:rec.entries})})
    blankLedger(plan)
    message.value='Фактические суммы сохранены.'
  })
}
const workspace=portable ? null : useWorkspaceStore()
function buildReport(){
  const state=!saved.value ? 'Черновик плана' : changed.value ? 'Несохранённые изменения факта' : 'План · версия '+saved.value.revision
  return financeReport(company.value,snapshot(),saved.value?ledger.value:[],
    demo || !workspace || workspace.profile.email.endsWith('@demo.invalid'),state)
}
function download(){
  const text=exportFinance(snapshot(),saved.value?ledger.value:[],demo)
  if(!text){error.value='Проверьте суммы перед выгрузкой.';return}
  error.value=''
  const link=document.createElement('a')
  link.download='vector-finance-'+(demo?'demo-':'')+model.value.start+'.csv'
  link.href=URL.createObjectURL(new Blob([text],{type:'text/csv;charset=utf-8'}))
  link.click()
  setTimeout(()=>URL.revokeObjectURL(link.href),5000)
}
</script>

<template>
  <div :class="{ showcase:demo }">
    <div class="page-wrap finance" :inert="busy" :aria-busy="busy">
      <div v-if="demo" class="bar">
        <RouterLink class="wordmark" to="/demo">вектор<span class="wordmark-period">.</span></RouterLink>
        <PitchReset v-if="portable" />
        <RouterLink class="text-button" to="/demo#estimate"><AppIcon name="back"/>К демо</RouterLink>
      </div>
      <header class="bar">
        <div><h1>Финансовый интеллект</h1><p>{{ company }} <span v-if="demo" class="badge">Учебные данные</span></p></div>
        <div class="tools">
          <RouterLink v-if="!demo" class="button quiet" to="/demo/finance">Пример «Север»</RouterLink>
          <button class="button quiet" :disabled="!canSave || busy" @click="download">CSV</button>
          <ReportExport v-if="!portable" :disabled="!canSave || busy || loading" :build="buildReport"/>
        </div>
      </header>
      <LoadingState v-if="loading" label="Загружаем финансовые планы…"/>
      <div v-if="error" class="notice error" role="alert">{{ error }}
        <button v-if="!company" class="text-button" @click="load">Повторить</button>
        <RouterLink v-if="!company" class="text-button" to="/profile">Профиль компании</RouterLink>
      </div>
      <template v-if="!loading && company">
        <div v-if="plans.length || saved" class="bar">
          <label v-if="!demo">Финансовый план
            <select aria-label="Финансовый план" :value="saved?.id??''" :disabled="busy" @change="switchPlan">
              <option value="">Рабочий расчёт</option>
              <option v-for="p in plans" :key="p.id" :value="p.id">{{ p.title }} · {{ new Date(p.created_at).toLocaleString('ru') }}</option>
            </select>
          </label>
          <button v-if="saved" class="text-button" :disabled="busy" @click="backToDraft"><AppIcon name="back"/>К расчёту</button>
        </div>
        <div v-if="message" role="status" class="notice">{{ message }}</div>
        <section class="surface setup" v-if="!saved">
          <label>Бюджет внедрения, ₽<input type="number" v-model.number="draft.budget" min="0" max="3000000000000" step="0.01" placeholder="Укажите лимит" @input="adjusted"/></label>
          <label>Годовой дисконт, %<input type="number" v-model.number="draft.rate" min="0" max="1000" step="any" @input="adjusted"/></label>
          <label>Разброс экономии, ±%<input type="number" v-model.number="draft.spread" min="0" max="100" step="any" @input="adjusted"/></label>
          <button class="button primary" :disabled="!settingsOK(draft)||busy" @click="optimize"><AppIcon name="spark"/>Подобрать портфель</button>
          <small v-if="!settingsOK(draft)">Задайте бюджет до копеек, дисконт от 0 до 1000% и разброс от 0 до 100%.</small>
          <small v-else>Лимит применяется к разовым затратам. Дисконт и разброс — редактируемые допущения. Подбор заменит текущий выбор.</small>
        </section>
        <section v-else class="surface fixed">
          <h2>{{ model.title }}</h2>
          <p>Начало · {{ model.start }} · Бюджет {{ rub(Number(model.budget)) }} · Дисконт {{ model.rate }}% · Разброс ±{{ model.spread }}%</p>
          <details><summary>Состав плана · {{ projects.length }}</summary>
            <p v-for="p in projects" :key="p.name"><b>{{ p.name }}</b> · {{ p.source }} · {{ fmt(Number(p.hours)) }} ч/мес. · {{ p.hourly }} ₽/ч · {{ p.conversion }}% · внедрение {{ p.upfront }} ₽ · поддержка {{ p.monthly }} ₽/мес.</p>
          </details>
        </section>
        <div class="bar allocation" aria-live="polite">
          <b>В портфеле · {{ projects.length }}</b>
          <span v-if="result">Внедрение · {{ rub(result.upfront) }}</span>
          <b v-if="remaining!==null && result" :class="{loss:remaining<0}">{{ remaining<0?'Сверх бюджета':'Остаток бюджета' }} · {{ fmt(Math.abs(remaining)) }} ₽</b>
          <span v-else-if="!saved">Выберите проекты или запустите подбор</span>
        </div>
        <p v-if="notice&&!saved" class="notice" role="status">{{ notice }}</p>
        <FinanceChart v-if="chart.length" :series="chart" />
        <p v-else-if="projects.length" class="notice error">Для выбранных проектов нужны разные названия и заполненные параметры. Проверьте суммы, ставку и долю экономии.</p>
        <details class="help">
          <summary>Как рассчитаны NPV и сценарии</summary>
          <p>В начале вычитаем внедрение. Каждый из 12 месяцев экономия равна резерву часов × ставке × доле экономии. Вычитаем поддержку и делим поток месяца m на (1 + годовая ставка / 100) в степени m/12. Сумма приведённых потоков за вычетом внедрения — NPV. ROI и окупаемость считаются без дисконта.</p>
          <p>Состав портфеля одинаков во всех сценариях. Разброс меняет долю экономии относительно базы, максимум до 100%. Например, при разбросе 20% доля 50% превращается в 40% или 60%. По умолчанию ставка дисконта 15% годовых. Проверьте её для своей компании.</p>
        </details>

        <section v-if="!saved" class="surface projects">
          <div class="bar"><h2>Проекты автоматизации</h2><button class="text-button" @click="add"><AppIcon name="plus"/>Добавить проект</button></div>
          <p>Используйте замеры компании или введите свои. Подбор исключает убыточные и незаполненные проекты, из вариантов с одним названием выбирает максимум один. Проверьте, что трудозатраты не пересекаются.</p>
          <small v-if="incomplete">Требуют уточнения · {{ incomplete }} из {{ rows.length }}</small>
          <article v-for="(p,i) in rows" :key="i" :class="{selected:selected.includes(i)}">
            <div class="entry">
              <input type="checkbox" :aria-label="'Выбрать проект '+(p.name||i+1)" :checked="selected.includes(i)" @change="toggle(i)"/>
              <button :aria-expanded="open===i" @click="open=open===i?-1:i">
                <span><b>{{ p.name||'Новый проект' }}</b><small>{{ p.source }}</small></span>
                <span><small>Внедрение</small>{{ p.upfront===''?'—':rub(p.upfront) }}</span>
                <span><small>NPV за год</small><b :class="{loss:(values[i]?.npv??0)<0}">{{ values[i]?rub(values[i]!.npv):'Уточнить' }}</b></span>
                <AppIcon :name="open===i?'close':'plus'" :size="17"/>
              </button>
            </div>
            <div v-if="open===i" class="edit" @input="adjusted">
              <label v-if="p.source===manual">Название проекта<input v-model="p.name" maxlength="160" placeholder="Например, сверка счетов"/></label>
              <label v-for="f in fields" :key="f.key">{{ f.title }}<input v-model.number="p[f.key]" type="number" min="0" :max="f.max" step="any" placeholder="Нет данных" /></label>
              <small v-if="!complete(p)">Проверьте название, неотрицательные часы, суммы до копейки и долю от 0 до 100%. Неизвестные данные оставьте пустыми.</small>
              <RouterLink v-if="p.document" :to="{path:'/knowledge',query:{document:p.document,process:1,position:p.position}}" class="text-button">Открыть источник</RouterLink>
            </div>
          </article>
          <div class="save">
            <label v-if="!demo">Название плана<input v-model="draft.title" maxlength="120" @input="adjusted"/></label>
            <label>Первый месяц<input v-model="draft.start" type="month" min="1900-01" max="9998-12" @input="adjusted"/></label>
            <button class="button primary" :disabled="!canSave||busy" @click="confirmPlan">{{ demo?'Показать план и факт':'Зафиксировать план' }}</button>
          </div>
          <small>{{ demo?'Пример работает в браузере без сохранения.':'До подтверждения изменения остаются на странице. В план войдут только выбранные проекты, до 300 за раз.' }}</small>
        </section>
        <ActualLedger v-else-if="result" v-model="ledger" :projection="result" :rate="Number(model.rate)" :start="model.start" :demo="demo" :busy="busy" :changed="changed" @save="saveActuals" />
        <p v-if="saved && (error||message)" :class="['notice',{error}]">{{ error||message }}</p>
      </template>
    </div>
  </div>
</template>
<style scoped src="../design/finance.css"></style>
