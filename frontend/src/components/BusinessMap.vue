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
defineEmits<{ select: [id: string]; next: [id?: string, inputs?: Inputs] }>()
const list = ref(false)
const overview = computed(() => portfolio(props.processes))
const selected = computed(() => overview.value.ranked.find(item => item.scenario.id === props.active)!)
const routes = [
  'M400 250 C306 250 328 130 226 130',
  'M400 250 C494 250 472 130 574 130',
  'M400 250 C306 250 328 370 226 370',
  'M400 250 C494 250 472 370 574 370',
]
const nodes = computed(() => list.value ? overview.value.ranked : props.processes.map(
  p => overview.value.ranked.find(item => item.scenario.id === p.scenario.id)!,
))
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
      <div class="processes" :class="{ 'as-list': list }" role="group" aria-label="Процессы компании">
        <template v-if="!list">
          <div class="radar" aria-hidden="true"><i></i></div>
          <svg class="connections" viewBox="0 0 800 500" preserveAspectRatio="none" fill="none" aria-hidden="true">
            <g v-for="({ scenario }, i) in nodes" :key="scenario.id" :class="{ live: active === scenario.id }">
              <path :d="routes[i]" />
              <path class="pulse" :d="routes[i]" pathLength="100" />
            </g>
          </svg>
          <div class="engine" aria-hidden="true">
            <img src="../assets/prism.webp" alt="" fetchpriority="high" />
          </div>
        </template>
        <button v-for="({ scenario, time, money }) in nodes" :key="scenario.id"
                :aria-pressed="active === scenario.id" class="process-node" :data-process="scenario.id"
                @click="$emit('select', scenario.id)">
          <span class="node-label"><span class="node-icon"><AppIcon :name="scenario.id" :size="21" /></span>{{ scenario.label }}</span>
          <span class="node-saved"><b>{{ format(time.saved) }}</b> ч/мес.</span>
          <span v-if="list" class="node-cost">{{ money ? rub(money.net) + '/мес.' : 'Нет расчёта' }}</span>
          <span v-else class="node-bar" aria-hidden="true"><i :style="{width: scenario.reduction + '%'}"></i></span>
        </button>
        <div class="map-legend"><AppIcon name="clock" :size="16" />{{ list ? 'Экономия времени и эффект за месяц' : 'Экономия времени за месяц' }}</div>
      </div>

      <aside class="process-info" :key="active" aria-live="polite">
        <div class="process-top" :data-process="active">
          <span class="node-icon"><AppIcon :name="active" :size="23" /></span>
          <b>{{ selected.scenario.label }}</b>
          <small v-if="selected.time.saved && selected.time.saved === overview.ranked[0]?.time.saved"><AppIcon name="spark" :size="15" /> Приоритет</small>
        </div>
        <h2>{{ selected.scenario.title }}</h2>
        <p>{{ selected.scenario.problem }}</p>
        <div class="time-bars">
          <div>Сейчас <b>{{ format(selected.time.before) }} ч</b></div>
          <span></span>
          <div>После автоматизации <b>{{ format(selected.time.after) }} ч</b></div>
          <span><i :style="{width: (100 - selected.scenario.reduction) + '%'}"></i></span>
        </div>
        <div class="process-forecast">
          <div><small>Эффект в месяц</small><strong>{{ selected.money ? rub(selected.money.net) : 'Нет данных' }}</strong></div>
          <div><small>Окупаемость</small><strong>{{ selected.money ? paybackText(selected.money.payback) : 'Нет данных' }}</strong></div>
        </div>
        <RouterLink to="/demo#process" class="button quiet"><AppIcon name="grid" /> Схема процесса</RouterLink>
        <button class="button primary" @click="$emit('next')">Настроить расчёт <AppIcon name="arrow" /></button>
      </aside>
    </div>

    <section class="summary-strip">
      <div><AppIcon name="clock" /><span>Всего за месяц</span><strong>{{ format(overview.total) }} ч</strong></div>
      <div><AppIcon name="sales" /><span>Все процессы за месяц</span><strong>{{ overview.net === null ? 'Нет данных' : rub(overview.net) }}</strong></div>
      <div class="summary-insight">
        <AppIcon name="spark" /><b>С чего начать</b>
        <p v-if="overview.total && overview.ranked[0]">
          «{{ overview.ranked[0].scenario.label }}» даёт наибольшую экономию времени — {{ format(overview.ranked[0].time.saved) }} ч в месяц.
        </p>
        <p v-else>По текущим целям ни один процесс не высвобождает время.</p>
      </div>
    </section>
    <details class="map-help">
      <summary>Как посчитан прогноз</summary>
      <p>Данные демонстрационные. Полосы на карте показывают долю времени, которую можно освободить. Приоритет получает процесс с наибольшей экономией часов. Денежный эффект учитывает долю времени, которая снизит расходы, и затраты на сопровождение. Разовые вложения входят в расчёт окупаемости.</p>
      <p>Итоги складываются по независимым процессам. Сопровождение оплачивается для каждого процесса отдельно, поэтому убыточный пилот может уменьшить общий эффект. Параметры каждого процесса можно изменить в разделе «Расчёт и ТЗ». Если данных недостаточно, общий денежный эффект не показывается.</p>
    </details>
  </div>
</template>
