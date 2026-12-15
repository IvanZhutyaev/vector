<script setup lang="ts">
import { computed } from 'vue'
import CompanyMap from '../CompanyMap.vue'
import LoadingState from '../LoadingState.vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { usePageLoad } from '../../stores/usePageLoad'
import { requestStatusText } from '../../utils/labels'
import { available, priorities } from '../../services/navigation'

const workspace=useWorkspaceStore()
const platform=usePlatformStore()
const developer=computed(()=>workspace.profile.role==='developer')
const {pending,reload}=usePageLoad(async()=>{
  await platform.loadWorkspace()
  if(developer.value) await platform.loadExecutorData()
})
const tasks=computed(()=>workspace.requests.filter(t=>developer.value || t.companyId===workspace.companyId))
const proposals=computed(()=>workspace.proposals.filter(p=>tasks.value.some(t=>t.id===p.requestId)))
const open=computed(()=>tasks.value.filter(t=>available(t) && !workspace.declined.includes(t.id)))
const active=computed(()=>tasks.value.filter(t=>t.state==='PILOT_ACTIVE').length)
const queue=computed(()=>priorities(tasks.value,proposals.value,developer.value))
const first=computed(()=>queue.value[0])
const latest=computed(()=>(developer.value ? open.value : tasks.value).slice(0,4))
const metrics=computed(()=>developer.value ? [
  { icon:'compass', label:'Открытые запросы', value:open.value.length, to:'/opportunities' },
  { icon:'send', label:'Мои отклики', value:proposals.value.filter(p=>['accepted','selected'].includes(p.status)).length, to:'/my-proposals' },
  { icon:'bookmark', label:'Сохранено', value:workspace.saved.length, to:'/saved' },
] : [
  { icon:'briefcase', label:'Мои запросы', value:tasks.value.length, to:'/requests' },
  { icon:'file', label:'Отклики на рассмотрении', value:proposals.value.filter(p=>p.status==='accepted' && tasks.value.some(t=>t.id===p.requestId && t.status==='review')).length, to:'/proposals' },
  { icon:'flag', label:'Пилоты в работе', value:active.value, to:'/management' },
])
const hero=computed(()=>{
  if (first.value) {
    const { task, action, to } = first.value
    return { title:task.title, description:requestStatusText(task)+' · '+task.budget+' · Срок '+task.timeline.toLowerCase(), action, to }
  }
  if(developer.value) return { title:'Найдите проект по своим навыкам', description:'Уточните специализацию, ставку и опыт. Заказчик увидит их при сравнении исполнителей.', action:'Открыть профиль', to:'/profile' }
  if(workspace.diagnosticId) return { title:'Продолжите диагностику', description:'Ответы сохранены. Уточните задачу и согласуйте критерии успеха.', action:'Продолжить', to:'/new-request' }
  return { title:'Что стоит автоматизировать?', description:'Загрузите регламент или таблицу. Аудит покажет, где команда теряет время и сколько часов можно освободить.', action:'Аудит документа', to:'/knowledge?audit=1' }
})
const shortcuts=computed(()=>developer.value ? [
  { to:'/my-proposals', icon:'send', label:'Мои предложения' },
  { to:'/saved', icon:'bookmark', label:'Сохранённое' },
  { to:'/profile', icon:'user', label:'Мой профиль' },
] : [
  hero.value.to === '/knowledge?audit=1'
    ? { to:'/diagnostics', icon:'spark', label:'История диагностик' }
    : { to:'/knowledge?audit=1', icon:'documents', label:'Аудит документа' },
  { to:'/finance', icon:'ruble', label:'Подобрать портфель' },
  { to:'/management', icon:'sales', label:'Отчёт руководителя' },
])
</script>

<template>
  <div class="page-wrap dashboard">
    <header class="section-heading">
      <div>
        <span class="eyebrow">{{ developer?'Кабинет исполнителя':'Кабинет руководителя' }}</span>
        <h1>{{ (developer?workspace.profile.name:workspace.profile.company) || 'Обзор проектов' }}</h1>
      </div>
      <RouterLink class="button primary" :to="developer?'/opportunities':'/new-request'">
        <AppIcon :name="developer?'compass':'plus'"/>{{ developer?'Найти проект':'Новый запрос' }}
      </RouterLink>
    </header>
    <LoadingState v-if="pending" label="Проверяем запросы и отклики…"/>
    <section v-else-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p><button class="button outline" @click="reload">Попробовать снова</button>
    </section>
    <template v-else>
      <div v-if="platform.proposalWarning" class="notice" role="alert">
        {{ platform.proposalWarning }} <button class="text-button" @click="reload">Повторить загрузку</button>
      </div>
      <section class="next-step">
        <div class="art" aria-hidden="true">
          <svg viewBox="0 0 480 300" fill="none">
            <g transform="rotate(-25 240 150)">
              <ellipse v-for="i in 10" :key="i" cx="240" cy="150" :rx="110+16*i" :ry="48+10*i" stroke="#d1eaff" :stroke-opacity=".44-i*.028"/>
              <circle cx="66" cy="150" r="4" fill="white"/><circle cx="446" cy="150" r="6" fill="#a2feff"/>
            </g>
          </svg>
          <img src="../../assets/prism.webp" alt="">
        </div>
        <span class="eyebrow"><AppIcon :name="first?'flag':'spark'" :size="16"/> {{ first?'Следующий шаг':developer?'Профиль':'Диагностика бизнеса' }}</span>
        <h2>{{ hero.title }}</h2>
        <p>{{ hero.description }}</p>
        <div class="hero-actions">
          <RouterLink class="button" :to="hero.to">{{ hero.action }} <AppIcon name="arrow"/></RouterLink>
          <RouterLink v-if="!developer" class="button" to="/copilot?intent=priority"><AppIcon name="copilot"/> Обсудить приоритеты</RouterLink>
        </div>
      </section>
      <nav class="metrics" aria-label="Сводка">
        <RouterLink v-for="m in metrics" :key="m.to" :to="m.to">
          <span><AppIcon :name="m.icon" :size="22"/></span>
          <b>{{ m.value }}</b>{{ m.label }}
        </RouterLink>
      </nav>
      <div class="dashboard-grid">
        <section class="surface main-surface">
          <div class="section-heading">
            <h2>{{ queue.length?'Требуют внимания':developer?'Открытые запросы':'Последние запросы' }}</h2>
            <RouterLink class="subtle-link" :to="developer?'/opportunities':'/requests'">{{ developer?'Все возможности':'Все запросы' }} <AppIcon name="arrow"/></RouterLink>
          </div>
          <template v-if="queue.length">
            <RouterLink v-for="{task,action,to} in queue.slice(0,5)" :key="task.id" class="project-row" :to="to">
              <span class="project-icon"><AppIcon name="clock"/></span>
              <span class="project-row-main"><strong>{{ task.title }}</strong><small>{{ requestStatusText(task) }} · {{ task.timeline }}</small></span>
              <span class="row-budget">{{ action }}</span><AppIcon name="arrow" :size="17"/>
            </RouterLink>
          </template>
          <template v-else>
            <RouterLink v-for="r in latest" :key="r.id" class="project-row" :to="(developer?'/opportunity/':'/request/')+r.id">
              <span class="project-icon"><AppIcon name="briefcase"/></span>
              <span class="project-row-main"><strong>{{ r.title }}</strong><small>{{ r.category }} · {{ r.posted }}</small></span>
              <span v-if="developer" class="row-budget">{{ r.budget }}</span>
              <span v-else class="status" :class="r.status">{{ requestStatusText(r) }}</span>
              <AppIcon name="arrow" :size="17"/>
            </RouterLink>
            <p v-if="!latest.length" class="missing">{{ developer?'Новых запросов пока нет. Проверьте приглашения в своих предложениях.':'Здесь появятся ваши запросы. Начните с диагностики или загрузите документ для аудита.' }}</p>
          </template>
        </section>
        <aside class="surface shortcuts">
          <h2>Быстрые действия</h2>
          <RouterLink v-for="a in shortcuts" :key="a.to" :to="a.to"><AppIcon :name="a.icon"/>{{ a.label }}<AppIcon name="arrow" :size="16"/></RouterLink>
        </aside>
      </div>
      <CompanyMap v-if="!developer && workspace.companyId" :company="workspace.companyId"/>
    </template>
  </div>
</template>
<style scoped>
.section-heading h1 { font-size:clamp(1.75rem,2.4vw,2.3rem) }
.eyebrow { margin-bottom:5px; text-transform:uppercase; font-size:.7rem }
.next-step { position:relative; isolation:isolate; overflow:hidden; padding:clamp(24px,2.6vw,42px); border-radius:var(--radius); background:radial-gradient(ellipse at 87% 90%,#58bfec55,transparent 42%),linear-gradient(113deg,#10225d,#253eae 57%,#416bf5); color:white }
.next-step .eyebrow { display:flex; align-items:center; gap:7px; color:#c7e4ff; margin-bottom:12px }
.next-step h2 { font-size:clamp(1.45rem,2.25vw,2.1rem); letter-spacing:-.043em; max-width:67% }
.next-step p { color:#e4ecff; font-size:.95rem; max-width:min(66%,60ch); margin:9px 0 22px }
.art { position:absolute; inset:0 0 0 auto; width:37%; z-index:-1; display:grid; place-items:center; pointer-events:none }
.art svg,.art img { position:absolute; width:120%; filter:drop-shadow(0 10px 19px #09134640) }
.art img { width:70%; height:86%; object-fit:contain; animation:settle .75s var(--enter) }
.hero-actions { display:flex; flex-wrap:wrap; gap:10px }
.hero-actions a { background:white; color:#143298 }
.hero-actions a + a { background:#ffffff0f; color:white; border-color:#ffffff60 }
.hero-actions a:hover { background:#e2ecff; color:var(--depth) }
.hero-actions a:focus-visible { outline-color:white }
.metrics { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:var(--gap) }
.metrics a { display:grid; grid-template-columns:auto 1fr; gap:2px 14px; align-items:center; padding:20px; font-size:.85rem; color:var(--muted); background:white; border:1px solid var(--line); border-radius:var(--radius); box-shadow:0 3px 8px #0f244703 }
.metrics a:hover { border-color:var(--optical) }
.metrics span { grid-row:span 2; padding:12px; border-radius:15px; color:var(--primary); background:var(--tint) }
.metrics a:nth-child(2) span { color:#713aca; background:#f3eeff }
.metrics a:nth-child(3) span { color:#057566; background:#dcf7ee }
.metrics b { font-size:1.75rem; line-height:1.2; color:var(--ink); font-weight:780; letter-spacing:-.045em }
.dashboard-grid { grid-template-columns:minmax(0,1.9fr) minmax(270px,1fr) }
.shortcuts h2 { font-size:1.18rem; margin-bottom:14px }
.shortcuts a { display:flex; align-items:center; gap:12px; padding:13px 0; font-size:.9rem; font-weight:660; color:var(--ink) }
.shortcuts a + a { border-top:1px solid var(--line) }
.shortcuts svg { color:var(--primary) }
.shortcuts svg:last-child { margin-left:auto }
.shortcuts a:hover { color:var(--primary) }
.missing { padding-block:16px; max-width:48ch; font-size:.95rem }
@media(max-width:1120px) {
  .dashboard-grid { grid-template-columns:1fr }
  .metrics a { padding:14px; column-gap:10px }
}
@media(max-width:740px) {
  .next-step { padding:20px }
  .next-step h2 { max-width:76% }
  .art { width:28%; height:108px; top:8px }
  .art img { width:90% }
  .next-step p { max-width:none; font-size:.89rem; margin:16px 0 }
  .hero-actions a { flex:1 1 190px }
  .metrics { gap:8px }
  .metrics a { grid-template-columns:1fr; align-content:start; padding:12px; gap:6px; font-size:.77rem; line-height:1.35; border-radius:14px }
  .metrics span { grid-row:auto; justify-self:start; padding:6px; border-radius:9px }
  .metrics svg { width:18px; height:18px }
  .metrics b { font-size:1.4rem }
}
@media(max-width:465px) { .metrics { grid-template-columns:1fr } .metrics a { display:flex; gap:12px; align-items:center; font-size:.88rem; padding:10px 14px } .metrics b { order:3; margin-left:auto } }
</style>
