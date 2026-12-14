<script setup lang="ts">
import { computed } from 'vue'
import { amount, type CompanyReport } from '../services/management'
import { rub } from '../services/economics'

const props = defineProps<{ state: CompanyReport['portfolio'] }>()
const segments = computed(() => [
  { title: 'Подбор', value: props.state.selection, color: '#315af1' },
  { title: 'Назначены', value: props.state.assigned, color: '#9e83ee' },
  { title: 'В пилоте', value: props.state.running, color: '#ffb24c' },
  { title: 'Завершены', value: props.state.completed, color: '#23b49c' },
])
const total = computed(() => segments.value.reduce((sum,s) => sum+s.value,0))
const ring = computed(() => {
  let pos = 0
  if (!total.value) return '#e8eef6'
  const colors = segments.value.filter(s => s.value).map(s => {
    const start = pos
    pos += 360 * s.value / total.value
    return s.color + ' ' + start + 'deg ' + pos + 'deg'
  })
  return 'conic-gradient(' + colors.join(',') + ')'
})
</script>
<template>
  <article class="surface portfolio">
    <div class="section-heading"><h2>Портфель проектов</h2><small>Сейчас</small></div>
    <div class="summary">
      <div class="ring" :style="{background: ring}"><div><strong>{{ total }}</strong><small>всего</small></div></div>
      <div class="stages">
        <div v-for="s in segments" :key="s.title"><i :style="{background:s.color}" />{{ s.title }}<b>{{ s.value }}</b></div>
      </div>
    </div>
    <div class="budget">
      <div><small>Бюджет до пилота</small><strong :title="state.budget != null ? rub(state.budget) : ''">{{ state.budget != null ? 'до ' + amount(state.budget) : '—' }}</strong></div>
      <div><small>В активных пилотах</small><strong :title="state.committed != null ? rub(state.committed) : ''">{{ state.committed != null ? amount(state.committed) : '—' }}</strong></div>
    </div>
    <small v-if="state.unpriced">Без верхней границы в ₽ · {{ state.unpriced }}</small>
  </article>
</template>
<style scoped>
.portfolio { display: flex; flex-direction: column; container-type: inline-size }
.summary { display: flex; gap: 7%; align-items: center; flex: 1; padding-block: 26px }
.ring { width: 45%; max-width: 168px; aspect-ratio: 1; padding: 5%; border-radius: 50%; display: grid }
.ring div { background: white; border-radius: 50%; display: grid; place-content: center; text-align: center }
.ring strong { font-size: clamp(20px, 9cqw, 34px); line-height: 1.15; letter-spacing: -.05em }
.stages { flex: 1; display: grid; gap: 13px; font-size: .83rem; color: var(--muted) }
.stages div { display: flex; gap: 8px; align-items: center }
.stages i { width: 9px; height: 9px; border-radius: 50%; flex: none }
.stages b { margin-left: auto; color: var(--ink) }
.budget { display: grid; grid-template-columns: repeat(2,1fr); gap: 12px; border-top: 1px solid var(--line); padding: 16px 0 6px }
.budget div { display: grid; gap: 4px; align-content: start }
.budget strong { font-size: 1.07rem; letter-spacing: -.03em }
@container (max-width: 310px) {
  .summary { gap: 5% }
  .ring { width: 39% }
  .stages, .budget small { font-size: .75rem }
  .budget strong { font-size: .91rem }
}
</style>
