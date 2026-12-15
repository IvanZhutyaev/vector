<script setup lang="ts">
import { computed } from 'vue'
import { monthName, reconcile, type Projection, type Actual } from '../services/finance'
import { rub } from '../services/economics'

const props=defineProps<{ projection:Projection; rate:number; start:string; demo:boolean; busy:boolean; changed:boolean }>()
const rows=defineModel<Actual[]>({required:true})
defineEmits<{ save:[] }>()
const result=computed(()=>reconcile(props.projection,props.rate,rows.value))
const amount=(n:number)=>result.value.measured?rub(n):'—'
</script>
<template>
  <section class="surface ledger">
    <h2>План и факт</h2>
    <p>Введите валовую экономию и расходы всего портфеля в рублях. Сравнение учитывает только заполненные периоды. Для отсутствия расходов введите 0.</p>
    <div class="metrics" aria-live="polite">
      <div><small>План за те же периоды</small><b>{{ amount(result.planned) }}</b></div>
      <div><small>Фактический эффект</small><b>{{ amount(result.actual) }}</b></div>
      <div><small>Отклонение от плана</small><b :class="{loss:result.actual<result.planned}">{{ amount(result.actual-result.planned) }}</b></div>
    </div>
    <p v-if="result.months"><b>Экономия до расходов</b> · план {{ rub(result.plannedBenefit) }} · факт {{ rub(result.actualBenefit) }} · отклонение {{ rub(result.actualBenefit-result.plannedBenefit) }}</p>
    <p>Заполнено месяцев — {{ result.months }} из 12. {{ result.rows[0]?.net===null?'Внедрение пока не учтено.':'Внедрение учтено.' }}
      С учётом дисконта план — {{ amount(result.plannedPV) }}, факт — {{ amount(result.actualPV) }}.</p>
    <fieldset :disabled="busy">
      <div class="line labels"><span>Период</span><span>Экономия</span><span>Расходы</span><span>План</span><span>Факт</span><span>Разница</span></div>
      <div class="line" v-for="(r,i) in rows" :key="i">
        <b>{{ monthName(start,i) }}</b>
        <label><small>Экономия</small><input v-if="i" v-model.number="r.benefit" :aria-label="'Экономия за месяц '+i" type="number" step="0.01" min="0" placeholder="—" /><span v-else>—</span></label>
        <label><small>Расходы</small><input v-model.number="r.cost" :aria-label="i?'Расходы за месяц '+i:'Внедрение по факту'" type="number" step="0.01" min="0" placeholder="—"/></label>
        <span><small>План</small>{{ rub(result.rows[i]!.expected) }}</span>
        <span><small>Факт</small>{{ result.rows[i]!.net===null?'—':rub(result.rows[i]!.net!) }}</span>
        <span :class="{loss:(result.rows[i]!.delta??0)<0}"><small>Разница</small>{{ result.rows[i]!.delta===null?'—':rub(result.rows[i]!.delta!) }}</span>
      </div>
    </fieldset>
    <p v-if="result.invalid" role="alert">Заполните обе суммы за каждый выбранный месяц. Укажите неотрицательные суммы с точностью до копейки или очистите обе ячейки.</p>
    <div v-if="!demo" class="form-actions"><small>{{ changed?'Есть несохранённые изменения':'Данные сохранены' }}</small>
      <button class="button primary" :disabled="busy || result.invalid || !changed" @click="$emit('save')">Сохранить факт</button>
    </div>
  </section>
</template>
<style scoped>
.ledger {display:grid;gap:14px;font-size:.88rem}
fieldset {border:0;padding:0;min-width:0;margin:0}
.metrics,.line {display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;align-items:center}
.metrics div {padding:16px;border-radius:14px;background:var(--canvas)}
.metrics b {display:block;font-size:1.15rem}
.line {grid-template-columns:1fr 1.15fr 1.15fr repeat(3,1fr);padding:7px 0;border-bottom:1px solid var(--line);font-size:.86rem}
.line input {font-size:.85rem;min-height:38px;padding:6px 9px;border-radius:10px}
.line small {display:none}
.loss,[role=alert]{color:var(--danger)}
.labels {color:var(--muted)}
@media(max-width:1000px){
  .line{grid-template-columns:repeat(3,minmax(0,1fr));padding:14px 0}
  .labels{display:none}.line small{display:block}
}
@media(max-width:580px){.metrics{grid-template-columns:1fr}.metrics div{padding:10px}.line{gap:6px;font-size:.77rem}.line input{padding:5px}}
</style>
