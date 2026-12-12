<script setup lang="ts">
import { computed, onMounted } from 'vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { money, pilotStatusText, trustCriterionName, trustStatusText, verificationStatusText } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

const isDeveloper = computed(() => workspace.profile.role === 'developer')

function onCatalogSkillChange(event: Event) {
  const select = event.target as HTMLSelectElement
  const skillId = select.value
  select.value = ''
  if (!skillId) return
  const skill = platform.availableSkills.find(item => item.skill_id === skillId)
  if (skill) platform.toggleCatalogSkill(skill)
}

onMounted(async () => {
  await platform.refreshMe()
  await platform.loadWorkspace()
  if (isDeveloper.value) {
    await platform.loadExecutorData()
    if (workspace.executorProfileId) await platform.loadExecutor(workspace.executorProfileId)
  } else {
    await platform.loadCustomerReliability()
    await platform.loadCompanyVerification()
  }
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
<div class="page-intro">
<div>
<span class="eyebrow">ВАШЕ ПРОСТРАНСТВО</span>
<h1>{{ isDeveloper ? 'Профессиональный профиль' : 'Профиль компании' }}</h1>
<p>Информация помогает другой стороне лучше понять ваш контекст.</p>
</div>
</div>
<form class="surface profile-form" @submit.prevent="platform.saveProfile">
<template v-if="isDeveloper">
<div class="field-row">
<label>Имя <input v-model="workspace.profile.name" required />
</label>
<label>Специализация <input v-model="workspace.profile.specialty" required />
</label>
</div>
<div v-if="platform.executorDetail" class="field-row">
<label>Уровень <select v-model="platform.executorDetail.level">
<option value="specialist">Специалист</option>
<option value="junior">Начинающий специалист</option>
</select>
</label>
<label v-if="platform.executorDetail.level === 'junior'">Наставник <select v-model="platform.executorDetail.mentor_id">
<option value="">— без наставника —</option>
<option v-for="m in platform.mentorOptions" :key="m.id" :value="m.id">{{ m.headline || m.id }}</option>
</select>
</label>
</div>
<label>Технологии и инструменты <input v-model="workspace.profile.tools" required />
</label>
<label>Области экспертизы <textarea v-model="workspace.profile.expertise" rows="4" required>
</textarea>
</label>
<label>Предыдущий опыт <textarea v-model="workspace.profile.experience" rows="4" required>
</textarea>
</label>
<label>Интересующие проекты <textarea v-model="workspace.profile.interests" rows="3" required>
</textarea>
</label>
</template>
<template v-else>
<div class="field-row">
<label>Компания <input v-model="workspace.profile.company" required />
</label>
<label>Отрасль <input v-model="workspace.profile.industry" required />
</label>
</div>
<label>Тип бизнеса <input v-model="workspace.profile.businessType" required />
</label>
<label>ИНН компании <small>(для верификации бизнеса — 10 или 12 цифр)</small> <input v-model="workspace.profile.inn" placeholder="Например, 7707083893" inputmode="numeric" />
</label>
<label>О компании <textarea v-model="workspace.profile.description" rows="4" required>
</textarea>
</label>
<label>Основные процессы <textarea v-model="workspace.profile.process" rows="4" required>
</textarea>
</label>
<label>Текущие сложности <textarea v-model="workspace.profile.challenge" rows="3" required>
</textarea>
</label>
<label>Цель <textarea v-model="workspace.profile.goal" rows="3" required>
</textarea>
</label>
</template>
<div class="form-actions">
<button class="button primary" type="submit">Сохранить изменения <AppIcon name="check" :size="17" />
</button>
</div>
</form>
<section v-if="isDeveloper && platform.executorDetail?.trust_rating" class="surface content-section">
<span class="eyebrow">ВАШ TRUST SCORE</span>
<p>
<strong>{{ platform.executorDetail.trust_rating.score == null ? '—' : Math.round(platform.executorDetail.trust_rating.score) }}</strong> · {{ trustStatusText(platform.executorDetail.trust_rating.status) }} · покрытие данных {{ Math.round(platform.executorDetail.trust_rating.data_coverage) }}% · подтверждённых проектов: {{ platform.executorDetail.trust_rating.confirmed_pilot_count }}</p>
<ul class="kpi-list">
<li v-for="criterion in platform.executorDetail.trust_rating.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small>
</li>
</ul>
</section>
<section v-if="isDeveloper && platform.mentorPilots.length" class="surface content-section">
<div class="section-heading">
<div>
<span class="eyebrow">НАСТАВНИЧЕСТВО</span>
<h2>Пилоты подопечных</h2>
</div>
</div>
<p class="demo-note">Вы указаны наставником у начинающих специалистов. Здесь — их пилоты в режиме чтения: статус, KPI и история событий.</p>
<div v-for="pilot in platform.mentorPilots" :key="pilot.id" class="content-block">
<span>{{ pilot.is_microtask ? 'Микрозадача' : 'Пилот' }}</span>
<p>
<strong>{{ pilot.task_title || 'Задача' }}</strong>
<template v-if="pilot.junior_name"> · подопечный: {{ pilot.junior_name }}</template>
<template v-if="pilot.customer_company"> · заказчик: {{ pilot.customer_company }}</template>
</p>
<div class="proposal-meta">
<span class="status" :class="{ selected: pilot.status === 'ACCEPTED' }">{{ pilotStatusText(pilot.status) }}</span>
<strong>{{ money(pilot.agreed_amount, pilot.currency) }}</strong>
<small>{{ new Date(pilot.created_at).toLocaleDateString('ru-RU') }}</small>
</div>
<ul v-if="pilot.kpi_snapshot?.length" class="kpi-list">
<li v-for="kpi in pilot.kpi_snapshot" :key="kpi.name">
<strong>{{ kpi.name }}</strong>
<span v-if="kpi.baseline != null || kpi.target != null">: {{ kpi.baseline ?? '—' }} → {{ kpi.target ?? '—' }} {{ kpi.unit || '' }}</span>
<span v-if="platform.pilotKpiActual(pilot, kpi.name) != null"> · факт: {{ platform.pilotKpiActual(pilot, kpi.name) }}</span>
</li>
</ul>
</div>
</section>
<section v-if="isDeveloper" class="surface content-section">
<div class="section-heading">
<div>
<span class="eyebrow">НАВЫКИ</span>
<h2>Навыки из каталога</h2>
</div>
<button class="button quiet" type="button" @click="platform.saveSkills">Сохранить навыки</button>
</div>
<div class="tag-row">
<label v-for="skill in platform.mySkills" :key="skill.skill_id" class="check-line">
<input v-model="platform.mySkillSelection[skill.skill_id]" type="checkbox" /> {{ skill.name }} <small v-if="skill.verified">✓</small>
</label>
</div>
<div v-if="!platform.mySkills.length" class="empty-block">
<p>Навыки пока не выбраны.</p>
</div>
<div class="field-row">
<label>Добавить навык из каталога <select @change="onCatalogSkillChange">
<option value="">— выберите —</option>
<option v-for="skill in platform.availableSkills.filter(s => !platform.mySkills.some(m => m.skill_id === s.skill_id))" :key="skill.skill_id" :value="skill.skill_id">{{ skill.name }}</option>
</select>
</label>
</div>
</section>
<section v-if="isDeveloper" class="surface content-section">
<div class="section-heading">
<div>
<span class="eyebrow">ПОРТФОЛИО</span>
<h2>Проекты</h2>
</div>
</div>
<div v-for="project in platform.myProjects" :key="project.id" class="content-block">
<span>{{ project.project_status }}</span>
<p>
<strong>{{ project.title }}</strong>
<template v-if="project.industry"> · {{ project.industry }}</template>
</p>
<p v-if="project.description">{{ project.description }}</p>
<div v-if="project.technologies?.length" class="tag-row">
<span v-for="tech in project.technologies" :key="tech">{{ tech }}</span>
</div>
</div>
<div v-if="!platform.myProjects.length" class="empty-block">
<p>Портфолио пока пустое. Проекты учитываются в критериях matching.</p>
</div>
<div class="chat-review-fields">
<label>Название проекта <input v-model="platform.projectForm.title" maxlength="255" />
</label>
<label>Описание <textarea v-model="platform.projectForm.description" rows="2" maxlength="5000">
</textarea>
</label>
<div class="field-row">
<label>Технологии <input v-model="platform.projectForm.technologies" placeholder="Через запятую" />
</label>
<label>Отрасль <input v-model="platform.projectForm.industry" maxlength="100" />
</label>
</div>
</div>
<div class="form-actions">
<button class="button quiet" type="button" @click="platform.addProject">Добавить проект</button>
</div>
</section>
<section v-if="isDeveloper" class="surface content-section">
<div class="section-heading">
<div>
<span class="eyebrow">ВЕРИФИКАЦИЯ</span>
<h2>Юридический статус</h2>
</div>
</div>
<p v-if="platform.executorDetail">Статус: {{ verificationStatusText(platform.executorDetail.verification_status) }} · правовая форма: {{ platform.executorDetail.legal_form || 'не указана' }} · проверка документов: {{ verificationStatusText(platform.executorDetail.legal_verification_status) }}</p>
<div class="field-row">
<label>Правовая форма <select v-model="platform.legalFormSel">
<option value="">Не указана</option>
<option value="individual">Физическое лицо</option>
<option value="self_employed">Самозанятый</option>
<option value="individual_entrepreneur">ИП</option>
<option value="company">Юридическое лицо</option>
</select>
</label>
<label>ИНН <small>(для самозанятого/ИП — 12 цифр)</small> <input v-model="platform.verificationInn" placeholder="12 цифр" inputmode="numeric" />
</label>
</div>
<label>Ссылка на портфолио <small>(GitHub, Behance, сайт — помогает модератору)</small> <input v-model="platform.verificationPortfolio" placeholder="https://…" />
</label>
<div class="form-actions">
<button class="button quiet" type="button" @click="platform.submitVerification">Отправить на верификацию</button>
</div>
</section>
<section v-if="!isDeveloper && platform.companyVerification" class="surface content-section">
<span class="eyebrow">ВЕРИФИКАЦИЯ БИЗНЕСА</span>
<p>
Статус: <strong>{{ verificationStatusText(platform.companyVerification.verification_status) }}</strong>
<template v-if="platform.companyVerification.inn"> · ИНН {{ platform.companyVerification.inn }}</template>
</p>
<p v-if="platform.companyVerification.verification_status === 'pending'" class="demo-note">Заявка на проверке: модератор сверит ИНН с данными компании. Подтверждённый бизнес получает значок доверия у исполнителей.</p>
<p v-if="platform.companyVerification.verification_status === 'verified'" class="demo-note">Компания подтверждена платформой — исполнители видят это в карточке запроса.</p>
<p v-if="platform.companyVerification.verification_status === 'rejected'" class="demo-note">Заявка отклонена{{ platform.companyVerification.verification_note ? ': ' + platform.companyVerification.verification_note : '' }}. Проверьте ИНН и отправьте повторно.</p>
<p v-if="platform.companyVerification.verification_status === 'unverified'" class="demo-note">Укажите ИНН и сохраните профиль — заявка уйдёт на проверку модератору.</p>
</section>
<section v-if="!isDeveloper && platform.customerReliability" class="surface content-section">
<span class="eyebrow">НАДЁЖНОСТЬ ЗАКАЗЧИКА</span>
<p>
<strong>{{ platform.customerReliability.score == null ? '—' : Math.round(platform.customerReliability.score) }}</strong> · {{ trustStatusText(platform.customerReliability.status) }} · покрытие данных {{ Math.round(platform.customerReliability.data_coverage) }}% · принятых пилотов: {{ platform.customerReliability.confirmed_pilot_count }}</p>
<ul class="kpi-list">
<li v-for="criterion in platform.customerReliability.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small>
</li>
</ul>
<p class="demo-note">Этот рейтинг виден исполнителям: он отражает, как быстро вы принимаете результаты пилотов и насколько взвешенны ваши решения.</p>
</section>
<section class="surface content-section">
<div class="form-actions">
<button class="button quiet" type="button" @click="workspace.logout()">Выйти из аккаунта</button>
</div>
</section>
  </div>
</template>
