<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { forecast, paybackText, roiText, rub, type Costs } from '../services/economics'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ hours?: number; implementation?: number; portfolio?: boolean }>()
const costs = defineModel<Costs>({ default: () => reactive<Costs>({ hourly: '', conversion: '', upfront: '', monthly: '' }) })
const manualHours = ref<number | ''>('')
const saved = computed(() => props.hours ?? manualHours.value)
const result = computed(() => forecast(saved.value, costs.value))
const fields = [
  { key: 'hourly', label: 'Стоимость часа, ₽', max: 1e6 },
  { key: 'conversion', label: 'Доля времени с экономией, %', max: 100 },
  { key: 'upfront', label: 'Внедрение, ₽', max: 1e10 },
  { key: 'monthly', label: 'Сопровождение, ₽/мес.', max: 1e10 },
] as const
const chart = computed(() => {
  if (!result.value) return null
  const values = result.value.balances
  const min = Math.min(0, ...values)
  const max = Math.max(0, ...values)
  const y = (v: number) => 108 - 100 * (v - min) / (max - min || 1)
  return { zero: y(0), bars: values.map(v => ({ y: Math.min(y(v), y(0)), h: Math.abs(y(0)-y(v)), value: v })) }
})
</script>

<template>
  <section class="economics" :class="{ compact: hours === undefined }">
    <div>
      <span class="eyebrow"><AppIcon name="sales" :size="17" /> ПРОГНОЗ НА 12 МЕСЯЦЕВ</span>
      <h2>Экономика внедрения</h2>
      <p v-if="portfolio && hours !== undefined">В расчёте {{ hours.toLocaleString('ru-RU', { maximumFractionDigits: 2 }) }} ч в месяц по выбранным направлениям. Затраты укажите для всего набора. Значения остаются в браузере до ухода со страницы.</p>
      <p v-else-if="hours !== undefined">В расчёте {{ hours.toLocaleString('ru-RU', { maximumFractionDigits: 2 }) }} ч в месяц из сценария выше. Суммы для примера можно изменить.</p>
      <p v-else>Введите свои данные. Эти значения останутся в браузере до ухода со страницы и не попадут в публикацию.</p>
      <div class="cost-fields" @keydown.enter.prevent>
        <label v-if="hours === undefined">Освободится, ч/мес.
          <input v-model.number="manualHours" type="number" form="economics-only" min="0" max="1000000" step="any" placeholder="Часы" />
        </label>
        <label v-for="field in fields" :key="field.key">{{ field.label }}
          <input v-model.number="costs[field.key]" type="number" min="0" :max="field.max" step="any" form="economics-only" placeholder="Введите число" />
        </label>
      </div>
      <button v-if="implementation != null" class="text-button" type="button" @click="costs.upfront = implementation">Взять оценку внедрения · {{ rub(implementation) }}</button>
      <small>Учитывайте только время, которое снизит расходы, например оплату переработок. Если затраты останутся прежними, укажите 0%.</small>
    </div>
    <div v-if="result && chart" class="forecast">
      <div class="forecast-top">
        <div><small>Итог за первый год</small><strong :class="{ loss: result.annual < 0 }">{{ rub(result.annual) }}</strong></div>
        <div><small>ROI за год</small><strong>{{ roiText(result.roi) }}</strong></div>
      </div>
      <figure>
        <figcaption>Накопленный эффект с учётом внедрения</figcaption>
        <svg viewBox="0 0 390 120" role="img" :aria-label="'От ' + rub(-Number(costs.upfront)) + ' до ' + rub(result.annual)">
          <line x1="0" :y1="chart.zero" x2="390" :y2="chart.zero" stroke="#90a5d6" />
          <rect v-for="(bar, i) in chart.bars" :key="i" :x="i*30+4" :y="bar.y" :height="bar.h" width="22" rx="3"
                :fill="bar.value < 0 ? '#c06438' : '#3057ed'"><title>{{ i }} мес. · {{ rub(bar.value) }}</title></rect>
        </svg>
        <div class="months"><span>Старт</span><span>3 мес.</span><span>6 мес.</span><span>9 мес.</span><span>12 мес.</span></div>
      </figure>
      <div class="metric"><span>Эффект в месяц</span><b>{{ rub(result.net) }}</b></div>
      <div class="metric"><span>Окупаемость</span><b>{{ paybackText(result.payback) }}</b></div>
      <details>
        <summary>Как устроен расчёт</summary>
        <p>Экономия в месяц равна высвобождённым часам × стоимости часа × доле с экономией. Из {{ rub(result.benefit) }} вычитаем сопровождение. За год учитываем 12 таких месяцев и разовые затраты на внедрение.</p>
        <p>ROI равен годовому итогу, делённому на все затраты первого года. Окупаемость считаем с запуска при постоянном месячном эффекте, без дисконтирования.</p>
      </details>
    </div>
    <div v-else class="forecast waiting" role="status">
      <AppIcon name="sliders" :size="30" />
      <p>Для прогноза заполните все поля. Используйте неотрицательные значения и долю от 0 до 100%.</p>
    </div>
  </section>
</template>

<style scoped>
.economics { display: grid; grid-template-columns: minmax(0,1.43fr) minmax(0,1fr); gap: 22px; margin-top: 22px; font-variant-numeric: tabular-nums }
.economics > div { background: white; border-radius: 24px; padding: clamp(18px,2.4vw,36px); border: 1px solid var(--line) }
.economics .eyebrow { color: var(--primary); display: flex; gap: 8px; align-items: center }
.economics h2 { font-size: 1.53rem }
.economics p { font-size: .9rem; margin-top: 8px }
.economics small { display: block }
.cost-fields { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(204px,100%),1fr)); gap: 15px; margin: 20px 0 14px }
.cost-fields label { align-content: end; font-size: .84rem }
.cost-fields input { min-height: 44px; border-radius: 12px; border-color: #b7c4da }
.economics .forecast { background: #eaf1ff; border-color: #d3e2fe }
.forecast-top, .metric, .months { display: flex; justify-content: space-between; gap: 10px; flex-wrap: wrap }
.forecast-top strong { display: block; font-size: clamp(1.25rem,1.8vw,1.6rem); color: var(--depth); letter-spacing: -.04em }
.forecast-top .loss { color: #983802 }
figure { margin: 18px 0 }
figure svg { display: block; width: 100%; max-height: 155px; margin: 6px 0 0 }
figcaption, .months { font-size: .78rem; color: var(--muted) }
.metric { border-top: 1px solid #cddbf3; font-size: .9rem; padding: 8px 0 }
summary { font-size: .86rem; font-weight: 680; color: var(--primary); cursor: pointer; margin-top: 8px }
.waiting { display: grid; align-content: center; justify-items: center; text-align: center; color: var(--depth) }
.compact { grid-template-columns: 1fr; gap: 12px; margin: 0 }
.compact > div { padding: 18px; border-radius: 16px }
.compact .forecast { display: grid; grid-template-columns: 1fr 1fr; align-items: center; gap: 0 20px }
.compact .forecast figure { grid-column: 2; grid-row: 1 / 4; margin: 0 }
.compact details { grid-column: 1/-1 }
.compact .waiting { display: block }
.compact .waiting > svg { display: none }
@media (max-width: 930px) { .economics { grid-template-columns: minmax(0,1fr) } }
@media (max-width: 700px) { .compact .forecast { display: block } .compact .forecast figure { margin: 16px 0 } }
</style>
