<script setup lang="ts">
import { computed } from 'vue'
import type { ApiMatchDetails } from '../services/api'
const props = defineProps<{ details?: ApiMatchDetails }>()
const names: Record<string, string> = {
  skills: 'Обязательные навыки',
  technology_stack: 'Технологии',
  industry_experience: 'Опыт в отрасли',
  similar_verified_projects: 'Похожие проекты',
  budget_and_timeline: 'Бюджет и сроки',
  trust_history: 'История работы',
}
const rows = computed(() => Object.entries(props.details?.criteria ?? {})
  .filter(([, criterion]) => criterion.status !== 'not_applicable')
  .map(([key, item]) => ({ key, label: names[key] ?? key, ...item })))
</script>

<template>
  <details v-if="rows.length" class="evidence">
    <summary>Как оценили специалиста
      <span v-if="details?.verified_required_skills != null && details.criteria?.skills?.evidence?.length">
        Подтверждено навыков — {{ details.verified_required_skills }} из {{ details.criteria.skills.evidence.length }}
      </span>
    </summary>
    <div v-for="row in rows" :key="row.key">
      <b>{{ row.label }}</b>
      <strong>{{ row.score == null ? 'Мало данных' : Math.round(row.score) + ' / 100' }}</strong>
      <small v-for="(fact,i) in row.evidence" :key="i">{{ fact }}</small>
    </div>
    <small v-for="note in details?.limitations" :key="note">{{ note }}</small>
  </details>
</template>

<style scoped>
.evidence { width: 100%; padding: 12px 16px; background: var(--tint); border-radius: 14px; font-size: .88rem }
summary { color: var(--depth); cursor: pointer; font-weight: 720 }
summary span { display: block; font-size: .82rem; margin-top: 3px; font-weight: 550 }
.evidence div { display: grid; grid-template-columns: 1fr auto; gap: 4px; padding: 12px 0; border-bottom: 1px solid var(--line) }
strong { color: var(--primary) }
small { grid-column: 1/-1; display: block; margin-top: 4px }
</style>
