<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { linkTo, providers, scopes, sourceNames, type Turn } from '../services/copilot'
import ModelTiming from './ModelTiming.vue'
import AppIcon from './AppIcon.vue'
import PilotReview from './PilotReview.vue'
import { isProcess } from '../services/decision'
import { useRoute } from 'vue-router'
import CopilotScenario from './CopilotScenario.vue'

const props = defineProps<{ turn: Turn; busy: boolean }>()
defineEmits<{ follow: []; retry: [] }>()
const answer = computed(() => props.turn.reply)
const panel = ref<HTMLElement>()
const active = ref(0)
const expanded = ref(false)
const calculate = ref(false)
const plans = computed(() => answer.value.sources.filter(isProcess))
const route = useRoute()
const selectedPlan = ref(Math.max(0, plans.value.findIndex(p => p.id === route.query.document && p.position === Number(route.query.position))))
const selectedHours = ref(0)
const options = computed(() => answer.value.sources.filter(s => s.hours && s.hours > 0))
const results = computed(() => [
  { title: '', lines: answer.value.claims },
  { title: 'Возможные действия', lines: answer.value.steps },
])
async function show(n: number) {
  active.value = n
  expanded.value = true
  await nextTick()
  const card = panel.value?.querySelector<HTMLElement>('.citation.open')
  card?.querySelector('button')?.focus({ preventScroll: true })
  card?.scrollIntoView({ block: 'nearest' })
}
</script>

<template>
  <article class="turn">
    <div class="question">{{ turn.question }}</div>
    <div class="response surface">
      <div class="byline">
        <b><AppIcon name="copilot" /> Вектор</b>
        <span>{{ providers[answer.provider] }}</span>
        <ModelTiming :result="answer" />
        <small>{{ scopes[turn.scope] }}<template v-if="['all','management'].includes(turn.scope)"> · {{ answer.months }} мес.</template></small>
      </div>
      <p v-if="answer.topic === 'blocked'">Защитный фильтр отклонил запрос. Сформулируйте деловой вопрос и начните новую тему.</p>
      <p v-else-if="!answer.claims.length">Не нашёл подтверждённого ответа. Уточните процесс, выберите конкретный отчёт или <RouterLink class="text-button" to="/knowledge">добавьте документ</RouterLink>.</p>
      <small v-if="answer.limited && answer.claims.length">Доступны расчёты и выдержки из источников без генерации ответа моделью.</small>
      <p v-if="answer.conflict" class="conflict">В документах разные значения. Уточните у владельца процесса, какое правило действует.</p>
      <template v-for="group in results" :key="group.title">
        <h3 v-if="group.title && group.lines.length">{{ group.title }}</h3>
        <p v-for="(line, i) in group.lines" :key="i" class="fact-line">
          {{ line.text }}
          <button :aria-label="'К источнику ' + line.source" @click="show(line.source)">{{ line.source }}</button>
        </p>
      </template>
      <section v-if="answer.sources.length" ref="panel" class="references">
        <button class="toggle" :aria-expanded="expanded" @click="expanded = !expanded">
          <AppIcon name="documents" :size="17" /> Источники · {{ answer.sources.length }}
          <small v-if="answer.sources.some(s => s.kind === 'document')">{{ { hybrid:'Гибридный поиск', lexical:'Текстовый поиск', overview:'Выборка', none:'' }[answer.search] }}</small>
          <AppIcon :name="expanded ? 'close' : 'plus'" :size="16" />
        </button>
        <template v-if="expanded">
          <div v-for="(s,i) in answer.sources" :key="i" class="citation" :class="{open: active === i+1}">
            <button :aria-expanded="active===i+1" @click="active = active===i+1 ? 0 : i+1">
              <b>{{ i+1 }}</b>
              <span>{{ s.title }}<small>{{ sourceNames[s.kind] }} · {{ s.detail }}</small></span>
            </button>
            <template v-if="active === i+1">
              <p>{{ s.text }}</p>
              <RouterLink class="text-button" :to="linkTo(s,answer.months)">Открыть источник <AppIcon name="arrow" /></RouterLink>
            </template>
          </div>
        </template>
      </section>
      <template v-if="plans.length">
        <label v-if="plans.length>1">Процесс для решения
          <select v-model="selectedPlan">
            <option v-for="(p,i) in plans" :key="i" :value="i">{{ p.decision.plan.name }} · {{ p.title }}</option>
          </select>
        </label>
        <PilotReview v-for="(p,i) in plans" v-show="selectedPlan===i" :key="i" :source="p"
          :compare="/сравн|сценари/i.test(turn.question)" :risks="answer.topic==='risk'" />
      </template>
      <div class="foot">
        <button v-if="answer.topic!=='blocked'" class="text-button" :disabled="busy" @click="$emit('follow')"><AppIcon name="copilot" /> Уточнить</button>
        <button v-if="!plans.length && (answer.topic==='finance' || answer.topic==='priority' || options.length)" class="text-button" :aria-expanded="calculate" @click="calculate=!calculate"><AppIcon name="ruble" /> Сравнить бюджеты</button>
        <button class="icon-button" :disabled="busy" title="Повторить вопрос" aria-label="Повторить вопрос" @click="$emit('retry')"><AppIcon name="reset" :size="17" /></button>
      </div>
      <template v-if="calculate">
        <label v-if="options.length">Источник резерва
          <select v-model="selectedHours">
            <option v-for="(s,i) in options" :key="i" :value="i">{{ s.text.split('.')[0] }} · {{ s.hours?.toLocaleString('ru-RU',{maximumFractionDigits:2}) }} ч/мес.</option>
          </select>
        </label>
        <CopilotScenario :key="selectedHours" :initial="options[selectedHours]?.hours" />
      </template>
    </div>
  </article>
</template>

<style scoped>
.conflict { padding:12px; background:#fff3dc; color:#804309; border-radius:12px; font-weight:650 }
.turn { overflow-wrap: anywhere; display: grid; gap: 12px; grid-template-columns: minmax(0,1fr) }
.question { justify-self: end; padding: 14px 19px; border-radius: 20px 20px 5px 20px; background: var(--depth); color: white; font-size: .96rem; max-width: 90%; white-space: pre-wrap }
.response { display: grid; grid-template-columns: minmax(0,1fr); gap: 13px; padding-block-end: 14px }
.byline,.byline b,.foot,.toggle { display: flex; gap: 10px; align-items: center; flex-wrap: wrap }
.byline b { color: var(--primary) }
.byline span { padding: 4px 8px; border-radius: 8px; color: var(--depth); background: var(--tint); font-size: .75rem; font-weight: 720 }
.byline small { margin-left: auto }
h3 { font-size: 1rem; margin-top: 6px }
.fact-line { color: #233149; font-size: .95rem; white-space: pre-line }
.fact-line button,.citation b { display: inline-grid; place-items: center; color: var(--primary); background: #e6eeff; border-radius: 8px; height: 25px; width: 25px; font-size: .8rem; font-weight: 780 }
.fact-line button:hover { color: white; background: var(--primary) }
.references { border-top: 1px solid var(--line); padding-top: 7px }
.toggle { font-size: .87rem; font-weight: 720; min-height: 38px; width: 100%; color: var(--depth) }
.toggle > svg:last-child,.foot .icon-button { margin-left: auto }
.citation { border-radius: 14px; padding: 9px 14px }
.citation.open { background: #f3f7ff; scroll-margin-block: 20px 215px }
.citation > button { display: grid; grid-template-columns: auto 1fr; align-items: center; text-align: left; width: 100%; font-size: .86rem; font-weight: 700; gap: 10px }
.citation small { display: block }
.citation p { white-space: pre-wrap; font-size: .88rem; margin-top: 10px }
.foot { gap: 0 15px }
.foot button { font-size: .83rem }
.foot button:disabled { color: var(--muted) }
</style>
