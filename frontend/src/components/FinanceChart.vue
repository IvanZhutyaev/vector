<script setup lang="ts">
import { computed, ref } from 'vue'
import { scenarios, type Projection } from '../services/finance'
import { paybackText, roiText, rub } from '../services/economics'

const props = defineProps<{ series:Projection[] }>()
const active=ref(1)
const month=ref(12)
const current=computed(()=>props.series[active.value]!)
const colors=['#a14b1b','#244be8','#08735b']
const bounds=computed(()=>{
  const values=props.series.flatMap(s=>s.balances)
  const min=Math.min(0,...values),max=Math.max(0,...values)
  return min===max ? {min:-1,max:1} : {min,max}
})
function y(value:number) {
  const {min,max}=bounds.value
  return 12+150*(max-value)/(max-min)
}
const x=(n:number)=>8+n*40
const line=(s:Projection)=>s.balances.map((v,i)=>x(i)+','+y(v)).join(' ')
function point(e:PointerEvent){
  const box=(e.currentTarget as SVGSVGElement).getBoundingClientRect()
  month.value=Math.max(0,Math.min(12,Math.round(((e.clientX-box.left)*496/box.width-8)/40)))
}
</script>

<template>
  <section class="summary surface" aria-label="Прогноз портфеля">
    <div class="numbers">
      <small>{{ scenarios[active] }} сценарий · 12 месяцев</small>
      <h2>Чистая приведённая стоимость</h2>
      <strong :class="{loss:current.npv<0}">{{ rub(current.npv) }}</strong>
      <div><span>За год без дисконта</span><b>{{ rub(current.annual) }}</b></div>
      <div><span>Эффект в месяц</span><b>{{ rub(current.net) }}</b></div>
      <div><span>ROI за год</span><b>{{ roiText(current.roi) }}</b></div>
      <div><span>Окупаемость</span><b>{{ paybackText(current.payback) }}</b></div>
    </div>
    <div class="plot">
      <div class="caption"><b>Накопленный NPV</b><span>{{ month ? 'Месяц '+month : 'Внедрение' }} · {{ rub(current.balances[month]!) }}</span></div>
      <svg viewBox="0 0 496 174" preserveAspectRatio="none" @pointermove="point" @pointerdown="point"
        role="img" aria-label="Приведённая стоимость портфеля по месяцам. Горизонтальный пунктир обозначает ноль.">
        <path v-for="n in [0,3,6,9,12]" :key="n" :d="'M'+x(n)+' 8V166'" stroke="#e3eaf5" />
        <path :d="'M8 '+y(0)+'H488'" stroke="#6b819f" stroke-dasharray="4 5"/>
        <polygon :points="line(series[0]!)+' '+line(series[2]!).split(' ').reverse().join(' ')" fill="#244be80c"/>
        <path :d="'M'+x(month)+' 5V168'" stroke="#c1ccdf"/>
        <g v-for="(s,i) in series" :key="i" :style="{color:colors[i]}">
          <polyline :points="line(s)" fill="none" stroke="currentColor" :stroke-width="i===active?3:1.75"
            :stroke-dasharray="i===active?'none':'6 5'" vector-effect="non-scaling-stroke" />
          <circle :cx="x(month)" :cy="y(s.balances[month]!)" :r="i===active?5:3" fill="currentColor"/>
        </g>
      </svg>
      <div class="ticks"><small v-for="n in [0,3,6,9,12]" :key="n">{{ n }}</small></div>
      <input v-model.number="month" type="range" min="0" max="12" step="1" aria-label="Месяц расчёта NPV"
        :aria-valuetext="month+' мес. '+rub(current.balances[month]!)"/>
    </div>
    <div class="cases" role="group" aria-label="Сценарий портфеля">
      <button v-for="(s,i) in series" :key="i" :style="{'--accent':colors[i]}" :aria-pressed="active===i" @click="active=i">
        <span>{{ scenarios[i] }}</span><b>{{ rub(s.npv) }}</b>
      </button>
    </div>
  </section>
</template>
<style scoped>
.summary {display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:18px;padding:14px}
.numbers {background:linear-gradient(125deg,#142c68,#183eae);color:white;padding:clamp(16px,2vw,26px);border-radius:16px}
.numbers small {color:#dae6ff}
.numbers h2 {font-size:1rem;font-weight:600;letter-spacing:0;margin-top:12px}
.numbers strong {display:block;font-size:clamp(1.7rem,2.4vw,2.45rem);letter-spacing:-.04em;margin-bottom:12px}
.loss {color:#ffd4b5}
.numbers div,.caption,.ticks,.cases button {display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:4px 10px}
.numbers div {font-size:.84rem;padding:5px 0;border-top:1px solid #ffffff36}
.plot {display:grid;align-content:center;padding:4px 10px;gap:6px}
.caption {font-size:.92rem}
.caption span {color:var(--depth);font-weight:700}
svg {width:100%;height:174px;cursor:crosshair;touch-action:pan-y}
.plot input {padding:0;min-height:20px;accent-color:var(--primary);cursor:pointer}
.cases {grid-column:1/-1;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px}
.cases button {border-radius:13px;border:1px solid var(--line);font-size:.84rem;padding:11px 14px;text-align:left}
.cases button[aria-pressed=true] {border-color:var(--accent);background:color-mix(in srgb,var(--accent) 6%,white)}
.cases span::before {content:"";display:inline-block;width:9px;height:9px;margin-right:8px;background:var(--accent);border-radius:50%}
.cases b {color:var(--accent);font-size:1rem}
@media(max-width:740px){.summary,.cases{grid-template-columns:minmax(0,1fr)}.cases{gap:6px}.cases button{padding:8px 11px}.plot{padding:0}svg{height:125px}}
</style>
