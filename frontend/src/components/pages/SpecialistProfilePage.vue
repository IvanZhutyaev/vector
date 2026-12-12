<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { trustCriterionName, trustStatusText } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()
const route = useRoute()

const developerId = computed(() => String(route.params.id || ''))
const currentDeveloper = computed(() => workspace.catalog.developers.find(d => d.id === developerId.value) || workspace.developerFor(developerId.value))
const memberSinceDate = computed(() => {
  const iso = platform.executorDetail?.created_at || currentDeveloper.value.memberSince
  return iso ? new Date(iso).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' }) : ''
})

async function load() {
  await platform.refreshMe()
  await platform.loadWorkspace()
  await platform.loadSpecialistsDirectory()
  await platform.loadExecutor(developerId.value)
}

onMounted(load)
watch(developerId, load)
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
<div class="page-intro">
<div>
<RouterLink class="back-link" to="/specialists">
<AppIcon name="back" :size="17" /> К специалистам</RouterLink>
<span class="eyebrow">ПРОФИЛЬ СПЕЦИАЛИСТА</span>
<h1>{{ currentDeveloper.name }}</h1>
<p>{{ currentDeveloper.title }}</p>
</div>
</div>
<div class="detail-grid">
<section class="surface content-section">
<div class="profile-heading">
<span class="person-avatar extra-large" :class="currentDeveloper.color">{{ currentDeveloper.initials }}</span>
<div>
<h2>{{ currentDeveloper.name }}</h2>
<p>{{ currentDeveloper.title }} · {{ currentDeveloper.location }}</p>
</div>
</div>
<div class="content-block">
<span>О СПЕЦИАЛИСТЕ</span>
<p>{{ currentDeveloper.bio }}</p>
</div>
<div v-if="platform.executorDetail?.trust_rating" class="content-block">
<span>VECTOR TRUST SCORE</span>
<p>
<strong>{{ platform.executorDetail.trust_rating.score == null ? '—' : Math.round(platform.executorDetail.trust_rating.score) }}</strong> · {{ trustStatusText(platform.executorDetail.trust_rating.status) }} · покрытие данных {{ Math.round(platform.executorDetail.trust_rating.data_coverage) }}% · подтверждённых проектов: {{ platform.executorDetail.trust_rating.confirmed_pilot_count }}</p>
<ul class="kpi-list">
<li v-for="criterion in platform.executorDetail.trust_rating.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small>
</li>
</ul>
</div>
<div v-if="platform.executorReviews?.summary?.count" class="content-block">
<span>ОТЗЫВЫ · {{ platform.executorReviews.summary.count }} · ср. оценка {{ platform.executorReviews.summary.avg_rating != null ? platform.executorReviews.summary.avg_rating.toFixed(1) : '—' }}</span>
<ul class="kpi-list">
<li v-for="review in platform.executorReviews.items" :key="review.id">
<strong>{{ review.author.name }}</strong> · {{ review.rating }}/5 <small>{{ new Date(review.created_at).toLocaleDateString('ru-RU') }}</small>
<p>{{ review.text }}</p>
</li>
</ul>
</div>
<div v-else-if="platform.executorReviews" class="content-block">
<span>ОТЗЫВЫ</span>
<p>Отзывов пока нет — они появятся после завершённых пилотов.</p>
</div>
<div v-if="platform.executorDetail" class="content-block">
<span>ЮРИДИЧЕСКИЙ СТАТУС</span>
<p>{{ platform.executorDetail.legal_form || 'Не указан' }} · {{ platform.executorDetail.verification_status === 'verified' || platform.executorDetail.legal_verification_status === 'verified' ? 'проверен платформой' : 'не проверен' }}</p>
</div>
<div class="content-block">
<span>НАВЫКИ И ИНСТРУМЕНТЫ</span>
<div class="tag-row">
<span v-for="skill in currentDeveloper.skills" :key="skill">{{ skill }}</span>
</div>
</div>
<div v-if="platform.executorDetail?.projects?.length" class="content-block">
<span>ПРОЕКТЫ В ПОРТФОЛИО</span>
<ul class="kpi-list">
<li v-for="project in platform.executorDetail.projects" :key="project.id">
<strong>{{ project.title }}</strong>
<small v-if="project.verification_status === 'verified'"> · проверен</small>
<small v-else-if="project.verification_status"> · {{ project.verification_status }}</small>
<p v-if="project.description">{{ project.description }}</p>
<p v-if="project.technologies?.length" class="demo-note">{{ project.technologies.join(', ') }}</p>
</li>
</ul>
</div>
<div v-if="platform.executorDetail?.portfolio_url" class="content-block">
<span>ПОРТФОЛИО</span>
<p><a :href="platform.executorDetail.portfolio_url" target="_blank" rel="noopener">{{ platform.executorDetail.portfolio_url }}</a></p>
</div>
</section>
<aside class="surface facts-card">
<span class="eyebrow">КРАТКО</span>
<div class="fact">
<span>Опыт</span>
<strong>{{ currentDeveloper.experience }}</strong>
</div>
<div class="fact">
<span>Город</span>
<strong>{{ currentDeveloper.location || '—' }}</strong>
</div>
<div v-if="memberSinceDate" class="fact">
<span>На платформе с</span>
<strong>{{ memberSinceDate }}</strong>
</div>
<RouterLink class="button dark full" to="/proposals">Смотреть предложения <AppIcon name="arrow" :size="17" />
</RouterLink>
</aside>
</div>
  </div>
</template>
