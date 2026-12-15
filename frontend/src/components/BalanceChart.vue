<script setup lang="ts">
import { computed, ref } from 'vue'
import { rub } from '../services/economics'

const props = defineProps<{ series: { balances: number[] }[] }>()
const month = ref(12)
const bounds = computed(() => {
  const values = props.series.flatMap(s => s.balances)
  const min = Math.min(0, ...values), max = Math.max(0, ...values)
  return min === max ? { min: -1, max: 1 } : { min, max }
})
function y(value: number) {
  const { min, max } = bounds.value
  return 10 + 140 * ((max - value) / (max - min))
}
const x = (n: number) => 8 + n * 40
function point(event: PointerEvent) {
  const box = (event.currentTarget as SVGSVGElement).getBoundingClientRect()
  month.value = Math.max(0, Math.min(12, Math.round(((event.clientX - box.left) * 496 / box.width - 8) / 40)))
}
</script>

<template>
  <figure>
    <figcaption>Накопленный эффект <span>{{ month ? 'Месяц ' + month : 'Внедрение' }}</span></figcaption>
    <div class="legend">
      <b v-for="(s,i) in series" :key="i" :class="{ alt:i }">{{ i ? 'Б' : 'А' }} · {{ rub(s.balances[month]!) }}</b>
    </div>
    <svg viewBox="0 0 496 160" preserveAspectRatio="none" @pointermove="point" @pointerdown="point"
      role="img" aria-label="Прогноз накопленного эффекта с момента внедрения до конца первого года. Пунктирная горизонталь обозначает ноль.">
      <path v-for="n in [0,3,6,9,12]" :key="n" :d="'M'+x(n)+' 8V152'" stroke="#e1e8f4" />
      <path :d="'M8 '+y(0)+'H488'" stroke="#8191aa" stroke-dasharray="4 5" />
      <path :d="'M'+x(month)+' 5V154'" stroke="#aab8d2" />
      <g v-for="(s,i) in series" :key="i" :class="{alt:i}">
        <polyline :points="s.balances.map((v,n) => x(n)+','+y(v)).join(' ')" fill="none" stroke="currentColor"
          stroke-width="3" :stroke-dasharray="i ? '7 5' : 'none'" vector-effect="non-scaling-stroke" />
        <circle :cx="x(month)" :cy="y(s.balances[month]!)" :r="i ? 3 : 5" fill="currentColor" />
      </g>
    </svg>
    <div class="ticks"><span v-for="n in [0,3,6,9,12]" :key="n">{{ n }}</span></div>
    <input v-model.number="month" type="range" min="0" max="12" step="1" aria-label="Месяц прогноза"
      :aria-valuetext="month + ' мес. ' + series.map(s=>rub(s.balances[month]!)).join(', ')" />
    <small>Пунктир по горизонтали — точка безубыточности. Потяните ползунок для просмотра по месяцам.</small>
  </figure>
</template>

<style scoped>
figure { margin:0; padding:14px; background:white; border:1px solid var(--line); border-radius:14px; min-width:0 }
figcaption,.ticks,.legend { display:flex; flex-wrap:wrap; gap:5px 16px; justify-content:space-between; align-items:center }
figcaption { font-weight:750; font-size:.94rem }
figcaption span,.ticks { font-weight:600; color:var(--muted); font-size:.77rem }
.legend,svg { color:var(--primary) }
.legend { justify-content:flex-start; margin-top:10px; font-size:1rem }
.alt { color:#08765b }
svg { display:block; width:100%; height:152px; cursor:crosshair; touch-action:pan-y }
input[type=range] { min-height:24px; padding:0; accent-color:var(--primary); cursor:pointer }
</style>
