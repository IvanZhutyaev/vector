<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import AppIcon from './AppIcon.vue'

type Step = { text: string; source?: number }
const props = defineProps<{ title: string; steps: Step[] }>()
const emit = defineEmits<{ cite: [index: number] }>()
const container = ref<HTMLDivElement>()
const diagram = ref<SVGSVGElement>()
const id = useId()
const width = ref(560)
const active = ref(-1)
const observer = new ResizeObserver(entries => {
  const size = entries[0]?.contentRect.width
  if (size) width.value = Math.max(255, Math.floor(size))
})
onMounted(() => observer.observe(container.value!))
onUnmounted(() => observer.disconnect())
watch(() => props.steps, () => { active.value = -1 })

const context = document.createElement('canvas').getContext('2d')!
context.font = 'bold 14px Arial'
function lines(text: string, limit: number) {
  const result: string[] = []
  let line = ''
  for (const word of text.split(/\s+/)) {
    if (line && context.measureText(line + ' ' + word).width > limit) {
      result.push(line)
      line = ''
    }
    if (line) line += ' '
    for (const c of word) {
      if (context.measureText(line + c).width > limit) {
        result.push(line)
        line = ''
      }
      line += c
    }
  }
  return [...result, line]
}

const gap = 32, pad = 14
const layout = computed(() => {
  const columns = Math.min(props.steps.length || 1, width.value >= 690 && props.steps.length % 3 === 0 ? 3 : width.value >= 488 ? 2 : 1)
  const w = (width.value - pad * 2 - gap * (columns - 1)) / columns
  const nodes = props.steps.map((step, index) => {
    const row = Math.floor(index / columns)
    const col = row % 2 ? columns - 1 - index % columns : index % columns
    return { ...step, row, x: pad + col * (w + gap), y: 0, h: 0,
      condition: /^(если|при условии|в случае)(?:\s|,)/i.test(step.text),
      lines: lines(step.text, w - 35) }
  })
  let y = pad
  for (let i = 0; i < nodes.length; i += columns) {
    const row = nodes.slice(i, i + columns)
    const h = 55 + 19 * Math.max(...row.map(n => n.lines.length))
    for (const node of row) Object.assign(node, { y, h })
    y += h + gap
  }
  const arrows = nodes.slice(1).map((next, i) => {
    const prev = nodes[i]!
    if (next.row !== prev.row) return 'M' + (prev.x + w/2) + ' ' + (next.y - gap) + 'v' + (gap - 5)
    const dir = next.x > prev.x ? 1 : -1
    return 'M' + (prev.x + (dir === 1 ? w : 0)) + ' ' + (prev.y + prev.h/2) + 'h' + dir * (gap - 5)
  })
  return { nodes, arrows, w, height: y - gap + pad }
})

function select(index: number) {
  active.value = index
  const source = props.steps[index]?.source
  if (source) emit('cite', source)
}
function download() {
  const svg = diagram.value!.cloneNode(true) as SVGSVGElement
  svg.setAttribute('width', String(width.value))
  svg.setAttribute('height', String(layout.value.height))
  const blob = new Blob([new XMLSerializer().serializeToString(svg)], { type: 'image/svg+xml;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = 'vector-process.svg'
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 5000)
}
</script>

<template>
  <div ref="container" class="process-flow">
    <div class="section-heading">
      <strong><AppIcon name="network" :size="17" /> {{ title }}</strong>
      <button type="button" class="text-button" aria-label="Скачать схему SVG" @click="download"><AppIcon name="download" /> SVG</button>
    </div>
    <svg ref="diagram" :viewBox="'0 0 ' + width + ' ' + layout.height" width="100%" role="group" :aria-label="title" font-family="Arial, sans-serif">
      <title>{{ title }}</title>
      <defs>
        <pattern :id="id + 'dots'" width="14" height="14" patternUnits="userSpaceOnUse"><circle cx="7" cy="7" r=".9" fill="#cbd8ef" /></pattern>
        <marker :id="id + 'tip'" markerWidth="7" markerHeight="7" refX="5" refY="3" orient="auto"><path d="M0 0L6 3L0 6Z" fill="#5277de" /></marker>
      </defs>
      <rect width="100%" height="100%" rx="16" fill="#f3f7ff" />
      <rect width="100%" height="100%" rx="16" :fill="'url(#' + id + 'dots)'" />
      <path v-for="arrow in layout.arrows" :key="arrow" :d="arrow" stroke="#5277de" stroke-width="1.6" :marker-end="'url(#' + id + 'tip)'" />
      <g v-for="(node, i) in layout.nodes" :key="i" :transform="'translate(' + node.x + ' ' + node.y + ')'"
        :role="node.source ? 'button' : undefined" :tabindex="node.source ? 0 : undefined"
        :aria-label="node.source ? node.text + '. Источник ' + node.source : undefined"
        @click="node.source && select(i)" @keydown.enter.prevent="select(i)" @keydown.space.prevent="select(i)">
        <rect :width="layout.w" :height="node.h" rx="13" :fill="active === i ? '#e5eeff' : '#fff'"
          :stroke="active === i ? '#244be8' : '#baccee'" stroke-width="1.3" />
        <path v-if="node.condition" d="M26 9L40 23L26 37L12 23Z" fill="#a86500" />
        <circle v-else cx="26" cy="23" r="12" :fill="i === steps.length - 1 ? '#08785c' : '#244be8'" />
        <text x="26" y="27" text-anchor="middle" fill="white" font-size="12" font-weight="bold">{{ i + 1 }}</text>
        <text x="46" y="27" font-size="11" font-weight="bold" :fill="node.condition ? '#925900' : '#445d88'">
          {{ node.condition ? 'УСЛОВИЕ' : 'ШАГ ' + (i + 1) }}
        </text>
        <text v-if="node.source" :x="layout.w - 15" text-anchor="end" y="27" fill="#244be8" font-size="13">[{{ node.source }}]</text>
        <text fill="#152744" font-size="14" font-weight="bold">
          <tspan v-for="(line, j) in node.lines" :key="j" x="16" :y="56 + j * 19">{{ line }}</tspan>
        </text>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.process-flow { margin: 12px 0; min-width: 0 }
.process-flow strong { display: flex; align-items: center; gap: 8px; font-size: .97rem }
.process-flow > svg { display: block; margin-top: 5px }
g[role=button] { cursor: pointer }
g[role=button]:hover rect, g:focus-visible rect { stroke: var(--primary); stroke-width: 2 }
@media print { button { display: none } }
</style>
