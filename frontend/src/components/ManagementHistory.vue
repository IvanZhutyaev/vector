<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { amount, fmt, shortMonth, totals, type Month } from '../services/management'
import { rub } from '../services/economics'

const props = defineProps<{ history: Month[] }>()
const mode = ref<'work'|'amount'>('work')
const focus = ref<number>()
const current = computed(() => props.history[focus.value ?? props.history.length-1]!)
const total = computed(() => totals(props.history))
const ceiling = computed(() => {
  const peak = Math.max(1,...props.history.flatMap(m => mode.value === 'work' ? [m.requests, m.accepted] : [m.amount]))
  return Math.ceil(peak / 4) * 4
})
watch(() => props.history, () => { focus.value = undefined })
function changeMonth(event: KeyboardEvent, i: number) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  const last = props.history.length - 1
  const positions: Record<string, number> = {
    ArrowLeft: Math.max(i - 1, 0), ArrowRight: Math.min(i + 1, last), Home: 0, End: last,
  }
  const next = positions[event.key]
  if (next === undefined) return
  event.preventDefault()
  const button = event.currentTarget as HTMLButtonElement
  button.parentElement?.querySelectorAll('button')[next]?.focus()
}
function scale(value: number) {
  return value >= 1e6 ? fmt(value/1e6) + ' млн' : value >= 1000 ? fmt(value/1000) + ' тыс.' : fmt(value)
}
function detail(m: Month) {
  return m.month + ' · Запросов ' + m.requests + ' · Запусков ' + m.pilots + ' · Принято ' + m.accepted + ' · ' + rub(m.amount)
}
</script>

<template>
  <article class="surface history">
    <div class="section-heading">
      <h2>Динамика проектов</h2>
      <div class="mode">
        <button :aria-pressed="mode === 'work'" @click="mode = 'work'">Количество</button>
        <button :aria-pressed="mode === 'amount'" @click="mode = 'amount'">Сумма</button>
      </div>
    </div>
    <div v-if="mode === 'work'" class="legend">
      <span>Запросы <b>{{ total.requests }}</b></span><span class="mint">Принятые пилоты <b>{{ total.accepted }}</b></span>
    </div>
    <div v-else class="legend"><span>Стоимость принятых пилотов <b :title="rub(total.amount)">{{ amount(total.amount) }}</b></span></div>
    <div class="plot">
      <div v-for="i in [0,1,2,3,4]" :key="i" class="gridline" :style="{ bottom: i * 25 + '%' }"><small>{{ scale(ceiling*i/4) }}</small></div>
      <div class="columns" role="group" aria-label="Месяцы проекта. Для выбора используйте стрелки влево и вправо" :class="{ compact: history.length > 6 }">
        <button v-for="(m,i) in history" :key="m.month" :aria-label="detail(m)" :aria-pressed="current === m"
          :tabindex="current === m ? 0 : -1" @keydown="changeMonth($event, i)"
          @click="focus = i" @pointerenter="focus = i" @focus="focus = i">
          <i :style="{ height: (mode === 'work' ? m.requests : m.amount) * 100 / ceiling + '%' }" />
          <i v-if="mode === 'work'" class="mint" :style="{ height: m.accepted * 100 / ceiling + '%' }" />
          <small>{{ shortMonth(m.month) }}</small>
        </button>
      </div>
    </div>
    <div v-if="!total.requests && !total.pilots && !total.accepted" class="caption">За этот период событий нет</div>
    <div v-else class="caption" aria-live="polite">
      <b>{{ shortMonth(current.month) }} {{ current.month.slice(0,4) }}</b>
      <span v-if="mode === 'work'">Запросов {{ current.requests }}</span>
      <span>Запусков {{ current.pilots }}</span><span>Принято {{ current.accepted }}</span>
      <span v-if="mode === 'amount'">{{ rub(current.amount) }}</span>
    </div>
  </article>
</template>

<style scoped>
.history { container-type: inline-size }
.mode { display: flex; padding: 3px; border-radius: 12px; background: var(--canvas) }
.mode button { font-size: .79rem; padding: 7px 10px; border-radius: 9px; color: var(--muted); font-weight: 690 }
.mode button[aria-pressed=true] { color: var(--primary); background: white; box-shadow: var(--shadow) }
.legend, .caption { display: flex; align-items: center; flex-wrap: wrap; gap: 7px 16px; font-size: .82rem; color: var(--muted) }
.legend { margin: 18px 0 25px }
.legend span { display: flex; align-items: center; gap: 6px }
.legend span::before { content: ''; width: 10px; height: 10px; background: var(--primary); border-radius: 3px }
.legend .mint::before, i.mint { background: #27baa2 }
b { color: var(--ink) }
.plot { height: 174px; margin: 0 0 42px 62px; position: relative }
.gridline { position: absolute; width: 100%; border-top: 1px dashed #dfe5ef }
.gridline small { position: absolute; right: calc(100% + 9px); top: 0; transform: translateY(-50%); font-size: .71rem; white-space: nowrap; font-variant-numeric: tabular-nums }
.columns { position: absolute; inset: 0; display: flex }
.columns button { flex: 1; position: relative; display: flex; align-items: flex-end; justify-content: center; gap: 5%; border-radius: 7px 7px 0 0 }
.columns button[aria-pressed=true] { background: #244be809 }
.columns button[aria-pressed=true] small { font-weight: 800; color: var(--primary) }
.columns small { position: absolute; top: calc(100% + 8px); font-size: .75rem; white-space: nowrap; text-transform: capitalize }
i { transition: height .2s ease-out; width: 32%; max-width: 25px; border-radius: 5px 5px 0 0; background: linear-gradient(#5279ff, #244be8) }
.caption { background: #f5f8fc; border-radius: 12px; padding: 10px 12px; font-size: .78rem }
.caption b { text-transform: capitalize }
@container (max-width: 515px) {
  .compact button:nth-child(odd) small { display: none }
  .plot { margin-left: 46px; height: 152px }
  .gridline small { font-size: .63rem; right: calc(100% + 3px) }
  .columns small { font-size: .68rem }
  .legend, .caption { gap: 6px 10px }
}
</style>
