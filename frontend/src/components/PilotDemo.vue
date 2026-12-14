<script setup lang="ts">
import { computed, ref } from 'vue'
import { format, impact, type Scenario } from '../services/demo'
import { baselineErrors, evaluate, matchTeam } from '../services/business'
import { forecast, rub, type Costs } from '../services/economics'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ scenario: Scenario; costs: Costs }>()
const team = computed(() => matchTeam(props.scenario.skills))
const chosen = ref(0)
const person = computed(() => team.value[chosen.value])
const running = ref(false)
const plan = computed(() => impact(props.scenario))
const minutes = ref<number | ''>(Number((plan.value.target * 0.95).toFixed(2)))
const errors = ref<number | ''>(2)
const result = computed(() => evaluate(props.scenario, minutes.value, errors.value))
const money = computed(() => result.value && forecast(result.value.saved, props.costs))
</script>

<template>
  <div class="stage-heading">
    <div>
      <h1>{{ running ? 'Результаты пилота' : 'Подбор исполнителя' }}</h1>
      <p>{{ scenario.label }} · {{ scenario.title }}</p>
    </div>
    <RouterLink class="text-button" to="/demo#estimate"><AppIcon name="back" /> К расчёту и ТЗ</RouterLink>
  </div>
  <div v-if="!running && person" class="map-layout">
    <section class="pilot-panel">
      <h2>Кандидаты на проект</h2>
      <p>Сначала показываем тех, кто владеет всеми навыками из ТЗ. При равном совпадении сравниваем сроки.</p>
      <button v-for="(candidate, i) in team" :key="candidate.name" :aria-pressed="chosen === i"
              @click="chosen = i" class="candidate">
        <span class="face">{{ candidate.name.split(' ').map(part => part[0]).join('') }}</span>
        <span><b>{{ candidate.name }}</b><small>{{ candidate.role }} · {{ candidate.days }} дней</small></span>
        <strong>{{ scenario.skills.length - candidate.missing.length }} из {{ scenario.skills.length }} навыков</strong>
      </button>
    </section>
    <aside class="pilot-panel">
      <h2>{{ person.name }}</h2>
      <div class="tag-row"><span v-for="skill in person.skills" :key="skill">{{ skill }}</span></div>
      <p>{{ person.missing.length ? 'Проверьте владение навыками ' + person.missing.join(', ') + '.' : 'Все навыки из задания подтверждены в демо-профиле.' }}</p>
      <div class="demo-note-box"><b>Цель за {{ person.days }} дней</b>{{ scenario.metric }} — с {{ format(scenario.minutes) }} до {{ format(plan.target) }} мин. Доля ошибок не должна вырасти.</div>
      <button class="button primary" @click="running = true">Смоделировать пилот <AppIcon name="arrow" /></button>
      <small>Профили и результаты вымышлены. Приглашение не отправляется.</small>
    </aside>
  </div>
  <div v-else class="map-layout">
    <section class="pilot-panel">
      <h2>Контрольная выборка</h2>
      <p>Исполнитель проекта — {{ person?.name }}. Измените результаты после внедрения и проверьте, выполнены ли оба критерия ТЗ.</p>
      <div class="sample">
        <b>Показатель</b><b>До</b><b>После</b>
        <label for="elapsed">Минут на операцию</label><span>{{ format(scenario.minutes) }}</span>
        <input id="elapsed" type="number" min="0" max="1440" step="0.01" v-model.number="minutes" />
        <label for="mistakes">Ошибок на 100 операций</label><span>{{ baselineErrors }}</span>
        <input id="mistakes" type="number" min="0" max="100" step="1" v-model.number="errors" />
      </div>
      <button class="text-button" @click="running = false"><AppIcon name="back" /> Сменить исполнителя</button>
    </section>
    <aside class="pilot-panel" aria-live="polite">
      <template v-if="result">
        <h2 :class="result.passed ? 'pass' : 'fail'">{{ result.passed ? 'Цель достигнута' : 'Нужна доработка' }}</h2>
        <div class="criterion" :class="result.timely ? 'pass' : 'fail'"><AppIcon :name="result.timely ? 'check' : 'close'" /> Время до {{ format(plan.target) }} мин</div>
        <div class="criterion" :class="result.accurate ? 'pass' : 'fail'"><AppIcon :name="result.accurate ? 'check' : 'close'" /> Ошибок на 100 операций — до {{ baselineErrors }}</div>
        <div class="demo-note-box"><b>Прогноз на месяц по выборке</b>
          {{ result.saved < 0 ? 'Дополнительная нагрузка' : 'Свободное время' }} — {{ format(Math.abs(result.saved)) }} ч
          <div v-if="money">Денежный эффект — {{ rub(money.net) }}</div>
        </div>
        <p>{{ result.passed ? 'Повторите замер на второй выборке перед запуском для всей команды.' : !result.accurate ? scenario.safeguard : 'Найдите самый долгий этап и повторите замер на сопоставимой выборке.' }}</p>
      </template>
      <p v-else>Укажите время от 0 до 1 440 минут и целое число ошибок от 0 до 100.</p>
      <RouterLink class="button primary" to="/demo">Вернуться на карту <AppIcon name="arrow" /></RouterLink>
    </aside>
  </div>
</template>

<style scoped>
.pilot-panel { padding: var(--space); display: flex; flex-direction: column; gap: 16px; align-items: stretch }
.pilot-panel p { font-size: .94rem }
.pilot-panel .button { margin-top: auto }
.candidate, .criterion { display: flex; align-items: center; gap: 14px }
.candidate { border-radius: 16px; text-align: left; border: 1px solid var(--line); padding: 16px; flex-wrap: wrap }
.candidate:hover, .candidate[aria-pressed=true] { border-color: var(--primary); background: var(--tint) }
.candidate strong { margin-left: auto; font-size: .86rem; color: var(--primary) }
.candidate small { display: block }
.face { width: 42px; height: 42px; border-radius: 50%; display: grid; place-items: center; color: var(--depth); background: var(--light); font-weight: 740 }
.sample { display: grid; grid-template-columns: 2fr .65fr 1fr; gap: 18px 10px; align-items: center; margin: 12px 0 }
.sample b { color: var(--muted); font-size: .89rem }
.sample input { min-height: 42px; padding: 8px }
.pass { color: var(--success) }
.fail { color: var(--danger) }
@media (max-width: 600px) {
  .candidate { gap: 8px; padding: 12px }
  .candidate strong { margin: 0 0 0 50px }
  .sample { grid-template-columns: 1.6fr .45fr 1fr }
}
</style>
