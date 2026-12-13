<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { platformApi, type ApiDiagnostic } from '../services/api'
import { latestProcesses, companyHistory } from '../services/memory'
import { format } from '../services/demo'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ company: string }>()
const records = ref<ApiDiagnostic[]>([])
const processes = computed(() => latestProcesses(companyHistory(records.value, props.company)))
const peak = computed(() => processes.value[0]?.facts.hours ?? 0)
const active = ref('')
const selected = computed(() => processes.value.find(p => p.id === active.value) ?? processes.value[0])
onMounted(async () => { records.value = await platformApi.listDiagnostics().catch(() => []) })
</script>
<template>
  <section v-if="selected" class="surface personal-map">
    <div class="section-heading">
      <div>
        <span class="eyebrow">ПО ВАШИМ ДИАГНОСТИКАМ</span>
        <h2>Карта нагрузки</h2>
      </div>
      <RouterLink class="subtle-link" to="/diagnostics">История <AppIcon name="arrow" :size="16" /></RouterLink>
    </div>
    <div class="map-content">
      <div>
        <button v-for="({ id, facts }) in processes" :key="id" :aria-pressed="selected.id === id" @click="active = id">
          <AppIcon :name="facts.category" />{{ facts.label }}
          <b>{{ facts.hours == null ? 'Нет замера' : format(facts.hours) + ' ч/мес.' }}</b>
          <span v-if="facts.hours != null" class="bar"><i :style="{width: (peak ? 100 * facts.hours / peak : 0) + '%'}"></i></span>
        </button>
      </div>
      <aside aria-live="polite">
        <small v-if="selected.date">{{ new Date(selected.date).toLocaleDateString('ru-RU') }} · {{ selected.facts.label }}</small>
        <h3>{{ selected.title }}</h3>
        <p v-if="selected.facts.hours != null">{{ format(selected.facts.volume!) }} операций × {{ format(selected.facts.minutes!) }} мин.</p>
        <strong v-if="selected.facts.saved_hours != null">По цели можно освободить {{ format(selected.facts.saved_hours) }} ч в месяц</strong>
        <p>{{ selected.facts.advice }}</p>
      </aside>
    </div>
    <small>Последний завершённый разбор каждого направления среди 50 недавних диагностик. Нагрузка рассчитана по вашим ответам.</small>
  </section>
</template>
<style scoped>
.personal-map { padding: var(--panel) }
.map-content { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-block: 14px; align-items: center }
button { display: grid; grid-template-columns: auto 1fr auto; width: 100%; gap: 8px; align-items: center; padding: 14px; font-size: .89rem; text-align: left; font-weight: 690; border-radius: 14px }
button[aria-pressed=true], button:hover { background: var(--tint) }
.bar { grid-column: 2/-1; background: var(--line); border-radius: 8px; height: 7px }
i { display: block; height: 100%; background: linear-gradient(90deg, #325aff, #4cb5fc); border-radius: inherit }
aside { padding: 20px; color: var(--depth); background: linear-gradient(120deg, #edf5ff, #ebeefe); border-radius: 18px; font-size: .9rem; display: grid; gap: 8px }
button svg, aside strong { color: var(--primary) }
@media (max-width: 760px) { .map-content { grid-template-columns: 1fr; gap: 10px } }
</style>
