<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest } from '../services/api'
import { portfolio, reconcile, type SavedPlan } from '../services/finance'
import { rub } from '../services/economics'
import { pilotStatusText } from '../utils/labels'
import AccountFactor from '../components/AccountFactor.vue'
import LoadingState from '../components/LoadingState.vue'
import AppIcon from '../components/AppIcon.vue'

type Company = { id:string; name:string }
type Permission = 'projects' | 'finance'
type Member = { id:string; email:string; permission:Permission; company:string }
type EventRow = { id:number; occurred_at:string; event:string; subject_id:string|null; company_id:string|null }
type Account = {
  id:string; enabled:boolean; owned:Company[]; members:Member[]
  shared:(Company & {permission:Permission})[]; events:EventRow[]
}
type Shared = {
  name:string; permission:Permission; plans:SavedPlan[]
  tasks:{title:string;status:string;deadline:string|null;pilot:string|null}[]
}
const account = ref<Account>()
const selected = ref('')
const shared = ref<Shared>()
const email = ref('')
const member = ref('')
const permission = ref<Permission>('projects')
const error = ref('')
const message = ref('')
const busy = ref(false)
const members = computed(()=>account.value?.members.filter(m=>m.company===selected.value) ?? [])
const permissions = { projects:'Проекты', finance:'Проекты и финансовые планы' }
const statuses:Record<string,string> = {
  DRAFT:'Черновик', PUBLISHED:'Опубликовано', MATCHING:'Подбор', IN_REVIEW:'Рассмотрение',
  ASSIGNED:'Исполнитель выбран', PILOT_ACTIVE:'Пилот в работе', COMPLETED:'Завершено', CANCELLED:'Отменено',
}
const labels:Record<string,string> = {
  'session.started':'Вход в аккаунт','session.revoked':'Сеанс завершён',
  'factor.enabled':'Включена двухфакторная защита','factor.disabled':'Защита отключена',
  'factor.recovered':'Вход по резервному коду','factor.verified':'Код подтверждён','factor.rejected':'Код отклонён',
  'team.projects':'Выдан доступ к проектам','team.finance':'Выдан доступ к проектам и финансам',
  'team.revoke':'Доступ отозван','team.view.projects':'Сотрудник открыл проекты','team.view.finance':'Сотрудник открыл проекты и финансы',
  'plan.created':'План зафиксирован','plan.updated':'Факт обновлён','task.overdue':'Отправлено напоминание о сроке',
  'document.insert':'Документ добавлен','document.update':'Документ заменён','document.delete':'Документ удалён',
}
function describe(event:string) {
  if(labels[event]) return labels[event]
  const [kind,state] = event.split('.')
  if(kind==='pilot' && state) return 'Пилот · '+pilotStatusText(state)
  return 'Задача · '+(statuses[state??''] ?? event)
}
function subject(row:EventRow) {
  const name=account.value?.owned.find(c=>c.id===row.company_id)?.name ?? 'Личный аккаунт'
  const person=account.value?.members.find(m=>m.id===row.subject_id)?.email
  return row.subject_id ? name+' · '+(person ?? row.subject_id.slice(0,8)) : name
}
const projections = computed(()=>shared.value?.plans.map(({baseline,actuals,revision})=>{
  const result=portfolio(baseline.projects,baseline)
  const fact=result && baseline.rate!=='' ? reconcile(result,baseline.rate,actuals) : undefined
  return {baseline,revision,result,fact}
}) ?? [])

async function refresh() {
  account.value=await apiRequest<Account>('/team')
  if (!account.value.owned.some(c=>c.id===selected.value)) selected.value=account.value.owned[0]?.id ?? ''
}
async function run(work:()=>Promise<void>){
  if (busy.value) return
  busy.value=true
  error.value=message.value=''
  shared.value=undefined
  try { await work() }
  catch(e){ error.value=e instanceof Error?e.message:'Повторите попытку.' }
  finally { busy.value=false }
}
function load(){ void run(refresh) }
onMounted(load)
function grant(id:string, address:string, role:Permission|'revoke') {
  void run(async()=>{
    await apiRequest('/team',{method:'POST',body:JSON.stringify({
      member:id,email:address,company:selected.value,permission:role,
    })})
    email.value=member.value=''
    permission.value='projects'
    message.value=role==='revoke'?'Доступ отозван.':'Права сохранены.'
    await refresh()
  })
}
function view(id:string){
  void run(async()=>{ shared.value=await apiRequest<Shared>('/team/'+id) })
}
function factorChanged(enabled:boolean) {
  if(account.value) account.value.enabled=enabled
  load()
}
</script>

<template>
  <div class="page-wrap team">
    <header class="section-heading">
      <h1>Команда и защита</h1>
      <button class="button quiet" :disabled="busy" @click="load"><AppIcon name="reset"/> Обновить</button>
    </header>
    <LoadingState v-if="busy" :compact="!!account" label="Обновляем права…"/>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="message" role="status">{{ message }}</p>
    <template v-if="account">
      <div class="columns">
        <section class="surface">
          <h2><AppIcon name="users"/> Сотрудники</h2>
          <p>Для получения доступа передайте владельцу компании свою почту и код сотрудника.</p>
          <code>{{ account.id }}</code>
          <form v-if="account.owned.length" @submit.prevent="grant(member,email,permission)">
            <label>Компания<select v-model="selected" :disabled="busy">
              <option v-for="c in account.owned" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select></label>
            <label>Почта сотрудника<input v-model.trim="email" type="email" required></label>
            <label>Код сотрудника<input v-model.trim="member" required maxlength="36" placeholder="Код из аккаунта сотрудника"></label>
            <label>Доступ на чтение<select v-model="permission">
              <option v-for="(label,key) in permissions" :key="key" :value="key">{{ label }}</option>
            </select></label>
            <button type="submit" class="button primary" :disabled="busy">Сохранить доступ</button>
          </form>
          <div v-for="m in members" :key="m.id" class="line">
            <div><b>{{ m.email }}</b><small>{{ permissions[m.permission] }}</small></div>
            <button class="text-button" :disabled="busy" @click="email=m.email;member=m.id;permission=m.permission">Изменить</button>
            <button class="text-button revoke" :disabled="busy" @click="grant(m.id,m.email,'revoke')">Отозвать</button>
          </div>
        </section>
        <AccountFactor :enabled="account.enabled" @changed="factorChanged"/>
      </div>
      <section v-if="account.shared.length" class="surface">
        <h2>Доступные компании</h2>
        <div class="line">
          <button v-for="c in account.shared" :key="c.id" class="button quiet" :disabled="busy" @click="view(c.id)">{{ c.name }} · {{ permissions[c.permission] }}</button>
        </div>
        <template v-if="shared">
          <h3>{{ shared.name }}</h3>
          <p v-if="!shared.tasks.length">Опубликованных проектов пока нет.</p>
          <div v-for="(t,i) in shared.tasks" :key="i" class="line">
            <b>{{ t.title }}</b><span>{{ t.pilot?pilotStatusText(t.pilot):statuses[t.status] }}</span>
            <span v-if="t.deadline">До {{ new Date(t.deadline).toLocaleDateString('ru') }}</span>
          </div>
          <template v-if="shared.permission==='finance'">
            <h3>Финансовые планы</h3>
            <p v-if="!projections.length">Зафиксированных планов пока нет.</p>
            <details v-for="(p,i) in projections" :key="i">
              <summary>{{ p.baseline.title }} · {{ p.baseline.start }} · версия {{ p.revision }}</summary>
              <p v-if="p.result">Внедрение {{ rub(p.result.upfront) }} · NPV {{ rub(p.result.npv) }} · За год {{ rub(p.result.annual) }}</p>
              <p v-if="p.fact?.measured">За заполненные периоды · план {{ rub(p.fact.planned) }} · факт {{ rub(p.fact.actual) }}</p>
              <div v-for="item in p.baseline.projects" :key="item.name" class="line">{{ item.name }} · {{ item.source }} · {{ item.hours }} ч/мес.</div>
            </details>
          </template>
        </template>
      </section>
      <section class="surface">
        <h2><AppIcon name="clock"/> Последние события</h2>
        <p v-if="!account.events.length">Здесь появятся события аккаунта и ваших компаний.</p>
        <div class="events">
          <div v-for="e in account.events" :key="e.id" class="line">
            <div><b>{{ describe(e.event) }}</b><small>{{ subject(e) }}</small></div>
            <time :datetime="e.occurred_at">{{ new Date(e.occurred_at).toLocaleString('ru') }}</time>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.columns {display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--gap);align-items:start}
section,form {display:grid;gap:14px}
h2,.line {display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.line {border-top:1px solid var(--line);padding:12px 0;font-size:.9rem}
.line div,.line b {flex:1 1 175px}
code {user-select:all;background:var(--tint);padding:12px;border-radius:12px;overflow-wrap:anywhere}
small,time {display:block;color:var(--muted);font-size:.82rem}
.events {max-height:430px;overflow:auto}
summary {cursor:pointer;color:var(--primary);font-weight:700}
details p {margin:10px 0}
[role=alert],.revoke {color:var(--danger)}
[role=status] {color:#096853}
@media(max-width:1050px){.columns {grid-template-columns:1fr}}
</style>
