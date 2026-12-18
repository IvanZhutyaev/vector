<script setup lang="ts">
import { computed, ref } from 'vue'
import { format } from '../services/demo'
import { portfolio, type Process } from '../services/business'
import { rub, paybackText } from '../services/economics'
import SeverDemo from './SeverDemo.vue'
import QuickDiagnosis from './QuickDiagnosis.vue'
import type { Inputs } from '../services/description'
import AppIcon from './AppIcon.vue'
import '../design/map.css'

const props = defineProps<{ processes: Process[]; active: string }>()
const emit = defineEmits<{ select: [id: string]; next: [id?: string, inputs?: Inputs] }>()
const list = ref(false)
const overview = computed(() => portfolio(props.processes))
const selected = computed(() => overview.value.ranked.find(item => item.scenario.id === props.active)!)
const otherLoss = computed(() => {
  const net = overview.value.net
  const current = selected.value.money?.net
  if (net === null || current === undefined) return 0
  return Math.max(0, Math.round(current - net))
})
const routes = [
  'M400 250 C306 250 328 130 226 130',
  'M400 250 C494 250 472 130 574 130',
  'M400 250 C306 250 328 370 226 370',
  'M400 250 C494 250 472 370 574 370',
]
const nodes = computed(() => list.value ? overview.value.ranked : props.processes.map(
  p => overview.value.ranked.find(item => item.scenario.id === p.scenario.id)!,
))
function navigate(e: KeyboardEvent, i:number) {
  if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
  const row = list.value ? 1 : 2
  const offsets:Record<string,number> = { ArrowRight:1, ArrowLeft:-1, ArrowUp:-row, ArrowDown:row, Home:-i, End:nodes.value.length-1-i }
  const offset = offsets[e.key]
  if (offset===undefined) return
  e.preventDefault()
  const index=Math.max(0, Math.min(i+offset,nodes.value.length-1))
  const button = e.currentTarget as HTMLButtonElement
  button.parentElement?.querySelectorAll<HTMLButtonElement>('.process-node')[index]?.focus()
  emit('select',nodes.value[index]!.scenario.id)
}
</script>

<template>
  <div class="map-page">
    <div class="stage-heading">
      <div>
        <h1>Карта бизнеса · «Север»</h1>
        <SeverDemo />
      </div>
      <div class="map-tools">
        <QuickDiagnosis v-if="nodes.some(node => node.scenario.keywords?.length)" :catalog="nodes.map(node => node.scenario)"
                        @apply="(id, inputs) => $emit('next', id, inputs)" />
        <div class="view-switch" role="group" aria-label="Вид процессов">
          <button :aria-pressed="!list" @click="list = false"><AppIcon name="network" :size="17" />Карта</button>
          <button :aria-pressed="list" @click="list = true"><AppIcon name="list" :size="17" />Список</button>
        </div>
      </div>
    </div>

    <div class="map-layout">
      <div class="processes" :class="{ 'as-list': list }" role="group" aria-label="Процессы компании" aria-describedby="map-hint">
        <template v-if="!list">
          <div class="radar" aria-hidden="true"><i></i></div>
          <svg class="connections" viewBox="0 0 800 500" preserveAspectRatio="none" fill="none" aria-hidden="true">
            <g v-for="({ scenario }, i) in nodes" :key="scenario.id" :class="{ live: active === scenario.id }">
              <path :d="routes[i]" /><circle :cx="i%2?535:265" :cy="i<2?137:363" r="3" />
              <path class="pulse" :d="routes[i]" pathLength="100" />
            </g>
          </svg>
          <div class="engine" aria-hidden="true">
            <img src="../assets/prism.webp" alt="" fetchpriority="high" />
          </div>
        </template>
        <button v-for="({ scenario, time, money },i) in nodes" @keydown="navigate($event,i)" :key="scenario.id"
                :aria-pressed="active === scenario.id" class="process-node" :data-process="scenario.id"
                @click="$emit('select', scenario.id)">
          <span class="node-label"><span class="node-icon"><AppIcon :name="scenario.id" :size="21" /></span>{{ scenario.label }}</span>
          <span class="node-saved"><b>{{ format(time.saved) }}</b> ч/мес.</span>
          <span v-if="list" class="node-cost">{{ money ? rub(money.net) + '/мес.' : 'Нет расчёта' }}</span>
          <span v-else class="node-bar" aria-hidden="true"><i :style="{width: scenario.reduction + '%'}"></i></span>
        </button>
        <div id="map-hint" class="map-legend"><AppIcon name="clock" :size="16" />{{ list ? 'Экономия времени и эффект за месяц' : 'Резерв времени в месяц' }}</div>
      </div>

      <aside class="process-info" aria-live="polite" aria-atomic="true">
        <div class="process-top" :data-process="active">
          <span class="node-icon"><AppIcon :name="active" :size="23" /></span>
          <b>{{ selected.scenario.label }}</b>
          <small v-if="selected.time.saved && selected.time.saved === overview.ranked[0]?.time.saved"><AppIcon name="spark" :size="15" /> Приоритет</small>
        </div>
        <h2>{{ selected.scenario.title }}</h2>
        <p>{{ selected.scenario.problem }}</p>
        <div class="time-bars" :key="active">
          <div>Сейчас <b>{{ format(selected.time.before) }} ч</b></div>
          <span></span>
          <div>После автоматизации <b>{{ format(selected.time.after) }} ч</b></div>
          <span><i :style="{width: (100 - selected.scenario.reduction) + '%'}"></i></span>
        </div>
        <div class="process-forecast">
          <div><small>По процессу в месяц</small><strong>{{ selected.money ? rub(selected.money.net) : 'Нет данных' }}</strong></div>
          <div><small>Окупаемость</small><strong>{{ selected.money ? paybackText(selected.money.payback) : 'Нет данных' }}</strong></div>
        </div>
        <div class="process-actions">
          <RouterLink to="/demo#process" aria-label="Схема процесса" class="button quiet"><AppIcon name="network"/> Схема</RouterLink>
          <button class="button primary" @click="$emit('next')">Настроить расчёт <AppIcon name="arrow" /></button>
        </div>
      </aside>
    </div>

    <section class="summary-strip">
      <div><AppIcon name="clock" /><span>Резерв в месяц</span><strong>{{ format(overview.total) }} ч</strong></div>
      <div><AppIcon name="sales" /><span>По компании в месяц</span><strong>{{ overview.net === null ? 'Нет данных' : rub(overview.net) }}</strong></div>
      <div class="summary-insight" aria-live="polite">
        <AppIcon name="spark" /><b>{{ otherLoss ? 'Почему итог ниже' : 'С чего начать' }}</b>
        <p v-if="otherLoss">У остальных процессов расходы на сопровождение превышают экономию на {{ rub(otherLoss) }} в месяц.</p>
        <p v-else-if="overview.total && overview.ranked[0]">
          «{{ overview.ranked[0].scenario.label }}» даёт наибольшую экономию времени — {{ format(overview.ranked[0].time.saved) }} ч в месяц.
        </p>
        <p v-else>По текущим целям ни один процесс не высвобождает время.</p>
      </div>
    </section>
    <div class="map-footer">
      <details class="map-help">
      <summary>Как посчитан прогноз</summary>
      <table class="map-breakdown">
        <caption>Расчёт за месяц по процессам</caption>
        <thead><tr><th scope="col">Процесс</th><th scope="col">Экономия</th><th scope="col">Эффект</th></tr></thead>
        <tbody>
          <tr v-for="{ scenario, money } in overview.ranked" :key="scenario.id">
            <th scope="row">{{ scenario.label }}</th>
            <td>{{ money ? rub(money.benefit) : '—' }}</td>
            <td>{{ money ? rub(money.net) : '—' }}</td>
          </tr>
        </tbody>
      </table>
      <p>Эффект равен экономии за вычетом сопровождения. Суммы в таблице округлены до рубля.</p>
      <p>Данные демонстрационные. Полосы на карте показывают долю времени, которую можно освободить. Приоритет получает процесс с наибольшей экономией часов. Денежный эффект учитывает долю времени, которая снизит расходы, и затраты на сопровождение. Разовые вложения входят в расчёт окупаемости.</p>
      <p>Итоги складываются по независимым процессам. Сопровождение оплачивается для каждого процесса отдельно, поэтому убыточный пилот может уменьшить общий эффект. Параметры каждого процесса можно изменить в разделе «Расчёт и ТЗ». Если данных недостаточно, общий денежный эффект не показывается.</p>
      </details>
      <RouterLink class="text-button" to="/demo/finance">Пример подбора портфеля <AppIcon name="arrow"/></RouterLink>
    </div>
  </div>
</template>
