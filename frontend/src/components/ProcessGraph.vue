<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import type { Plan, Entry } from '../services/discovery'

const props = defineProps<{ plan: Plan; longest: number }>()
const emit = defineEmits<{ select: [index: number] }>()
const future = ref(false)
const marker = useId()
const pitch = 246
const width = 206
const height = 94
const edges = computed(() => props.plan.steps.flatMap((step, index) =>
  step.depends.map(parent => ({ from: parent - 1, to: index, span: index - parent }))))
const top = computed(() => Math.max(0, ...edges.value.map(e => e.span - 1)) * 14 + 8)
function connector(from: number, to: number) {
  const x = from * pitch, end = to * pitch
  const y = top.value + height / 2
  if (to === from + 1) return 'M' + (x + width) + ' ' + y + ' H' + (end - 4)
  const lane = top.value - (to - from - 1) * 14
  return 'M' + (x + 156) + ' ' + top.value + ' V' + lane + ' H' + (end + 50) + ' V' + (top.value - 4)
}
function minutes(n: Entry) {
  return typeof n === 'number' ? n.toLocaleString('ru') + ' мин' : '—'
}
</script>

<template>
  <div class="graph" :class="{ future }">
    <div class="controls">
      <strong>Схема зависимостей</strong>
      <button :aria-pressed="!future" @click="future = false">Сейчас</button>
      <button :aria-pressed="future" @click="future = true">После внедрения</button>
    </div>
    <div class="scroll">
      <div class="canvas" :style="{ width: (plan.steps.length - 1) * pitch + width + 'px', height: top + height + 'px' }">
        <svg width="100%" height="100%" aria-hidden="true">
          <defs>
            <marker :id="marker" markerWidth="6" markerHeight="6" refX="5" refY="3" orient="auto">
              <path d="M0 0 L6 3 L0 6Z" fill="currentColor" />
            </marker>
          </defs>
          <path v-for="e in edges" :key="e.from + '-' + e.to" :d="connector(e.from, e.to)"
                stroke="currentColor" stroke-width="1.5" fill="none" :marker-end="'url(#' + marker + ')'" />
        </svg>
        <button v-for="(step, i) in plan.steps" :key="i" :style="{ left: i * pitch + 'px', width: width + 'px', height: height + 'px' }"
            :class="{ slow: !future && longest > 0 && step.minutes === longest }"
            :title="'Перейти к этапу ' + (i+1)" @click="emit('select', i)">
          <b>{{ i+1 }} · {{ (future ? step.owner : step.role) || 'Роль не задана' }}</b>
          <span>{{ (future ? step.proposal : step.action) || 'Уточните действие' }}</span>
          <small>{{ minutes(future ? step.target : step.minutes) }} · {{ step.depends.length ? 'После ' + step.depends.join(', ') : 'Старт' }}</small>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.graph { padding:14px; border:1px solid var(--line); background:white; border-radius:16px; margin:12px 0; --accent:var(--primary); --fill:var(--tint) }
.future { --accent:var(--success); --fill:#e9f8f2 }
.controls { display:flex; flex-wrap:wrap; gap:5px; align-items:center; font-size:.86rem }
.controls strong { margin-right:auto }
.controls button { border-radius:9px; padding:6px 10px; font-size:.82rem }
.controls [aria-pressed=true] { color:white; background:var(--accent) }
.scroll { overflow-x:auto; padding:5px 3px }
.canvas { position:relative; margin:auto }
svg { color:var(--accent) }
.canvas button { position:absolute; bottom:0; text-align:left; border-radius:12px; padding:8px 12px; display:grid; align-content:space-between; font-size:.8rem; background:var(--fill); color:var(--ink); border:1px solid transparent }
.canvas button:hover { border-color:var(--accent) }
.canvas .slow { background:#fff3dd; --accent:#914310 }
.canvas b,.canvas small { color:var(--accent); overflow:hidden; white-space:nowrap; text-overflow:ellipsis }
.canvas span { display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow:hidden; overflow-wrap:anywhere; line-height:1.35 }
@media(max-width:600px){ .controls strong { width:100% } }
</style>
