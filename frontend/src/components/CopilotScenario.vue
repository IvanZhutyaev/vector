<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { compareCosts } from '../services/copilot'
import { roiText, paybackText, rub, type Costs } from '../services/economics'

const props = defineProps<{ initial?: number }>()
const hours = ref<number | ''>(props.initial ? Number(props.initial.toFixed(2)) : '')
const costs = reactive<Costs>({ hourly: '', conversion: '', monthly: '', upfront: '' })
const alternative = ref<number | ''>('')
const result = computed(() => compareCosts(hours.value, costs, alternative.value))
</script>
<template>
  <section class="scenario">
    <h3>Если изменить бюджет</h3>
    <p>Меняется разовая стоимость внедрения. Сравнение за 12 месяцев выполняется в браузере. В чат эти числа не отправляются.</p>
    <div class="fields">
      <label>Резерв, ч/мес.<input v-model.number="hours" type="number" step="any" min="0" max="1000000" /></label>
      <label>Ставка, ₽/ч<input v-model.number="costs.hourly" type="number" min="0" max="1000000" /></label>
      <label>Доля экономии, %<input v-model.number="costs.conversion" type="number" min="0" max="100" /></label>
      <label>Поддержка, ₽/мес.<input v-model.number="costs.monthly" type="number" min="0" max="10000000000" /></label>
      <label>Внедрение, ₽<input v-model.number="costs.upfront" type="number" min="0" max="10000000000" /></label>
      <label>Новый бюджет, ₽<input v-model.number="alternative" type="number" min="0" max="10000000000" /></label>
    </div>
    <template v-if="result">
      <div class="compare">
        <div v-for="(r,i) in [result.baseline, result.changed]" :key="i">
          <small>{{ i ? 'Новый вариант' : 'Исходный вариант' }}</small>
          <strong>{{ rub(r.annual) }}</strong>
          <span>ROI · {{ roiText(r.roi) }}</span>
          <span>Окупаемость · {{ paybackText(r.payback) }}</span>
        </div>
      </div>
      <b role="status">Изменение эффекта за год · {{ result.delta > 0 ? '+' : '' }}{{ rub(result.delta) }}</b>
      <p>Из стоимости высвобождённого времени учитывается только доля, которая снизит расходы. Вычитаются внедрение и год поддержки.</p>
    </template>
    <small v-else>Заполните все поля неотрицательными числами. Доля экономии от 0 до 100%.</small>
  </section>
</template>
<style scoped>
.scenario { background: #f3f7ff; padding: 18px; border-radius: 18px; display: grid; gap: 12px; font-size: .85rem }
.fields, .compare { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(150px,100%),1fr)); gap: 12px }
label { font-size: .8rem; align-content: end }
input[type=number] { border-radius: 11px; min-height: 42px; background: white; border-color: #b7c8e3 }
.compare div { background: white; border-radius: 12px; padding: 14px; display: grid; gap: 5px }
.compare strong { font-size: 1.18rem; color: var(--depth) }
</style>
