<script setup lang="ts">
import { computed, ref } from 'vue'
import { assumptions, reviewText, simulate, type ProcessSource, type ScenarioInputs } from '../services/decision'
import { rub, paybackText, roiText } from '../services/economics'
import BalanceChart from './BalanceChart.vue'
import PilotDraft from './PilotDraft.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ source: ProcessSource; compare: boolean; risks: boolean }>()
const plan = props.source.decision.plan
const a = ref(assumptions(plan))
const b = ref<ScenarioInputs>({ ...a.value, delay: 2 })
const comparison = ref(props.compare)
const variants = computed(() => comparison.value ? [a.value, b.value] : [a.value])
const results = computed(() => variants.value.map(simulate))
const series = computed(() => results.value.filter(v => v !== null))
const delta = computed(() => results.value[0] && results.value[1] ? results.value[1].annual - results.value[0].annual : null)
const fields: { key: keyof ScenarioInputs; text: string; max: number }[] = [
  { key:'hours', text:'Резерв, ч/мес.', max:1e6 }, { key:'hourly', text:'Ставка, ₽/ч', max:1e6 },
  { key:'conversion', text:'Доля экономии, %', max:100 }, { key:'upfront', text:'Внедрение, ₽', max:1e10 },
  { key:'monthly', text:'Поддержка, ₽/мес.', max:1e10 }, { key:'delay', text:'Задержка, мес.', max:12 },
]
function download() {
  const link = document.createElement('a')
  link.download = 'vector-pilot.txt'
  link.href = URL.createObjectURL(new Blob([reviewText(props.source, variants.value)], { type:'text/plain;charset=utf-8' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}
</script>

<template>
  <section class="review" aria-label="Анализ пилота">
    <div class="headline">
      <div><small>Пилот · модель {{ source.decision.revision }}</small><h3>{{ plan.name }}</h3></div>
      <button class="button quiet" :aria-pressed="comparison" @click="comparison=!comparison">{{ comparison ? 'Один сценарий' : 'Сравнить сценарии' }}</button>
    </div>
    <details class="risks" :open="risks">
      <summary>Риски и проверки · {{ source.decision.risks.length }}</summary>
      <small>По сохранённой модели до изменения сценариев</small>
      <div v-for="risk in source.decision.risks" :key="risk.reason">
        <b>{{ risk.reason }}</b><p>{{ risk.control }}</p>
      </div>
    </details>
    <div class="cards">
      <div v-for="(r,i) in results" :key="i" class="result" :class="{alt:i}">
        <b>Сценарий {{ i ? 'Б' : 'А' }} · первый год</b>
        <template v-if="r">
          <strong :class="{ loss:r.annual<0 }">{{ rub(r.annual) }}</strong>
          <span>{{ rub(r.net) }}/мес. после запуска</span>
          <small>Окупаемость · {{ paybackText(r.payback) }} <br />ROI · {{ roiText(r.roi) }}</small>
        </template>
        <p v-else>Проверьте исходные данные</p>
      </div>
    </div>
    <small v-if="comparison">Запуск по сценарию А через {{ a.delay === '' ? '—' : a.delay }} мес., по Б через {{ b.delay === '' ? '—' : b.delay }} мес. Задержка задана для сравнения.</small>
    <b v-if="delta !== null" role="status">Разница Б − А за год · {{ delta > 0 ? '+' : '' }}{{ rub(delta) }}</b>
    <BalanceChart v-if="series.length === variants.length" :series="series" />
    <details :open="comparison || !results[0]" class="inputs">
      <summary>Параметры прогноза</summary>
      <p>Сценарий А использует исходные параметры модели. В сценарии Б для примера запуск отложен на два месяца. Правки здесь не меняют модель.</p>
      <div class="grid" :class="{ pair:comparison }">
        <b>Параметр</b><b>А</b><b v-if="comparison">Б</b>
        <template v-for="f in fields" :key="f.key">
          <span>{{ f.text }}</span>
          <input v-for="(v,i) in variants" :key="i" v-model.number="v[f.key]" type="number" :step="f.key==='delay'?1:'any'"
            :aria-label="f.text+' · '+(i?'Б':'А')" min="0" :max="f.max" placeholder="—" />
        </template>
      </div>
      <p>Внедрение оплачивается сразу. Экономия и расходы на поддержку начинаются после задержки. Укажите неотрицательные значения, долю до 100% и задержку от 0 до 12 полных месяцев.</p>
      <button class="text-button" @click="a=assumptions(plan);b={...a,delay:2}">Вернуть исходные параметры</button>
    </details>
    <div class="actions">
      <PilotDraft :source="source" />
      <RouterLink class="text-button" :to="{path:'/finance',query:{document:source.id,position:source.position}}">Рассчитать NPV <AppIcon name="arrow"/></RouterLink>
      <button class="text-button" @click="download"><AppIcon name="download" /> Скачать отчёт</button>
    </div>
    <small>Задача использует этапы и цели сохранённой модели. Параметры сценариев останутся только в отчёте.</small>
  </section>
</template>

<style scoped>
.review,.cards,.result,.grid {display:grid;gap:12px;grid-template-columns:minmax(0,1fr)}
.review { background:var(--canvas); padding:clamp(10px,1.3vw,18px); border-radius:18px; font-size:.86rem }
.headline,.actions {display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:10px}
.review h3 {font-size:1.15rem}
.button {font-size:.84rem;min-height:40px;padding:8px 13px}
.cards {grid-template-columns:repeat(auto-fit,minmax(min(210px,100%),1fr))}
.result {background:var(--tint);border-radius:14px;padding:14px;gap:3px;color:var(--depth);border-left:4px solid var(--primary)}
.result.alt {background:#e2f6ef;color:#075b45;border-color:#08765b}
.result strong {font-size:1.43rem;font-variant-numeric:tabular-nums}
.loss {color:var(--danger)}
details {background:white;border-radius:12px;padding:12px}
summary {font-weight:740;cursor:pointer}
.risks {background:#fff4df;color:#753e12}
.risks div {padding-top:10px}
.risks p {color:#644628}
.inputs p {margin:10px 0}
.grid {grid-template-columns:1fr minmax(0,1fr);align-items:center;gap:7px}
.grid.pair {grid-template-columns:1.2fr repeat(2,minmax(0,1fr))}
.grid input {min-height:38px;border-radius:9px;padding:6px 8px;font-size:.86rem;min-width:0}
@media(max-width:520px){.grid.pair{font-size:.76rem;gap:5px}.grid input{font-size:.8rem;padding:5px}}
</style>
