<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { ApiError, hasAuthTokens, platformApi, saveAuthTokens } from '../services/api'
import { useWorkspaceStore, type Role } from '../stores/workspace'

const workspace = useWorkspaceStore()
const router = useRouter()
const step = ref(1)
const role = ref<Role | null>(null)
const profile = reactive({ ...workspace.profile })
const password = ref('')
const confirmation = ref('')
const serverError = ref('')
const errors = reactive<Record<string, string>>({})
const purpose = ['Выберите роль', 'Создайте аккаунт', 'Расскажите о себе']

onMounted(() => {
  // Уже авторизован — регистрация создаст «второй» аккаунт поверх текущей
  // сессии и сломает роли/компанию. Отправляем в приложение.
  if (hasAuthTokens()) router.replace('/dashboard')
})

function clearErrors() { for (const key of Object.keys(errors)) delete errors[key] }
function required(key: keyof typeof profile, label: string) {
  if (!String(profile[key]).trim()) errors[key] = `Укажите ${label}.`
}
function validateRole() {
  clearErrors()
  if (!role.value) errors.role = 'Выберите роль: бизнес или разработчик.'
  return !Object.keys(errors).length
}
function validateCredentials() {
  clearErrors()
  required('name', 'имя и фамилию')
  required('email', 'электронную почту')
  if (profile.email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(profile.email.trim())) errors.email = 'Введите адрес в формате name@example.com.'
  if ([...password.value].length < 8 || !password.value.trim()) errors.password = 'Пароль должен содержать не менее 8 символов.'
  else if (new TextEncoder().encode(password.value).length > 72) errors.password = 'Пароль слишком длинный. Максимум 72 байта.'
  if (!confirmation.value) errors.confirmation = 'Повторите пароль.'
  else if (password.value !== confirmation.value) errors.confirmation = 'Пароли не совпадают.'
  return !Object.keys(errors).length
}
function validateProfile() {
  clearErrors()
  if (role.value === 'customer') {
    required('company', 'название компании')
    required('businessType', 'тип бизнеса')
    required('industry', 'отрасль')
    required('description', 'описание компании')
    required('process', 'основной процесс')
    required('challenge', 'текущую сложность')
    required('goal', 'ожидаемый результат')
    if (profile.inn.trim() && !/^\d{10}$|^\d{12}$/.test(profile.inn.trim())) {
      errors.inn = 'ИНН должен содержать 10 или 12 цифр.'
    }
  } else {
    required('specialty', 'специализацию')
    required('tools', 'технологии и инструменты')
    required('expertise', 'области экспертизы')
    required('experience', 'опыт')
    required('interests', 'интересующие проекты')
  }
  return !Object.keys(errors).length
}
function next() {
  if (step.value === 1 && !validateRole()) return
  if (step.value === 2 && !validateCredentials()) return
  clearErrors()
  step.value += 1
}
function back() { if (step.value > 1) { clearErrors(); step.value -= 1 } }
async function finish() {
  if (!role.value || !validateProfile()) return
  Object.assign(workspace.profile, profile, { role: role.value, name: profile.name.trim(), email: profile.email.trim() })
  serverError.value = ''
  try {
    if (!hasAuthTokens()) {
      const [firstName = '', ...lastName] = profile.name.trim().split(/\s+/)
      const auth = await platformApi.register({
        email: profile.email.trim(),
        password: password.value,
        first_name: firstName,
        last_name: lastName.join(' '),
        role: role.value === 'developer' ? 'executor' : 'customer',
      })
      saveAuthTokens(auth.tokens)
      workspace.backendRole = auth.user.role
    } else {
      const me = await platformApi.getMe()
      workspace.backendRole = me.role
    }

    // Новый аккаунт: чистим companyId/diagnosticId/черновик чата,
    // оставшиеся от предыдущего пользователя в этой вкладке.
    workspace.resetSessionState()

    if (role.value === 'customer' && !workspace.companyId) {
      const company = await platformApi.createCompany({
        name: profile.company.trim(),
        industry: profile.industry.trim(),
        description: profile.description.trim(),
        inn: profile.inn.trim(),
        business_context: {
          business_type: profile.businessType.trim(),
          process: profile.process.trim(),
          challenge: profile.challenge.trim(),
          goal: profile.goal.trim(),
        },
      })
      workspace.companyId = String(company.id)
    }

    if (role.value === 'developer') {
      const skills = await platformApi.listSkills()
      const selectedNames = profile.tools.split(',').map(skill => skill.trim().toLocaleLowerCase('ru')).filter(Boolean)
      const selectedSkills = skills.filter(skill => selectedNames.includes(skill.name.toLocaleLowerCase('ru')))
      if (!selectedSkills.length) {
        throw new Error(`Укажите хотя бы один навык из каталога: ${skills.map(skill => skill.name).join(', ')}.`)
      }
      if (!workspace.executorProfileId) {
        const executor = await platformApi.createExecutorProfile({
          headline: profile.specialty.trim(),
          description: profile.expertise.trim(),
          specialization: profile.specialty.trim(),
          experience_years: Number.parseInt(profile.experience.match(/\d+/)?.[0] || '0', 10),
          availability: 'available',
          legal_form: '',
        })
        workspace.executorProfileId = String(executor.id)
      }
      await platformApi.replaceMySkills(selectedSkills.map(skill => ({
        skill_id: skill.skill_id,
        proficiency_level: 3,
      })))
    }

    workspace.chatAnswers = []
    workspace.chatAnswerTimes = []
    workspace.chatAssistantMessages = []
    workspace.diagnosticId = ''
    workspace.registered = true
    password.value = ''
    confirmation.value = ''
    router.replace('/dashboard')
  } catch (error) {
    serverError.value = error instanceof ApiError
      ? error.message
      : error instanceof Error
        ? error.message
        : 'Не удалось создать профиль. Проверьте соединение и попробуйте снова.'
  }
}
</script>

<template>
  <div class="registration">
    <aside class="registration-aside">
      <span class="registration-brand">вектор<span>.</span></span>
      <div class="optic" aria-hidden="true">
        <img src="../assets/prism.webp" width="1536" height="1024" alt="" fetchpriority="high" />
      </div>
      <div><h2>Одна платформа для задачи и решения.</h2><p>Коротко расскажите о себе. Мы откроем инструменты для вашей роли.</p></div>
    </aside>
    <main class="registration-main">
      <div class="registration-top"><span>Создание профиля</span><span>Шаг {{ step }} из 3 · <RouterLink to="/login">Войти</RouterLink></span></div>
      <div class="registration-progress" role="progressbar" :aria-valuenow="step" aria-valuemin="1" aria-valuemax="3" :aria-label="`Регистрация: шаг ${step} из 3`"><span :style="{ transform: `scaleX(${step / 3})` }"></span></div>
      <ol class="registration-step-list" aria-label="Этапы регистрации"><li v-for="(item, index) in purpose" :key="item" :class="{ active: step === index + 1, complete: step > index + 1 }"><span>{{ index + 1 }}</span>{{ item }}</li></ol>
      <Transition name="registration-step" mode="out-in">
        <form v-if="step === 1" key="role" class="registration-form" novalidate @submit.prevent="next">
          <span class="eyebrow">ВАША РОЛЬ</span><h1>Как вы будете работать?</h1><p>Роль определит доступные инструменты и ваш профиль.</p>
          <div class="registration-roles"><button type="button" class="registration-role" :class="{ selected: role === 'customer' }" :aria-pressed="role === 'customer'" @click="role = 'customer'; clearErrors()"><AppIcon name="building" :size="22" /><span><strong>Я представляю бизнес</strong><small>Хочу описать задачу и выбрать решение</small></span></button><button type="button" class="registration-role" :class="{ selected: role === 'developer' }" :aria-pressed="role === 'developer'" @click="role = 'developer'; clearErrors()"><AppIcon name="compass" :size="22" /><span><strong>Я разработчик</strong><small>Ищу проекты для своей специализации</small></span></button></div>
          <p v-if="errors.role" class="registration-error" role="alert">{{ errors.role }}</p>
          <div class="registration-actions"><button class="button quiet" type="button" disabled><AppIcon name="back" :size="17" /> Назад</button><button class="button primary" type="submit">Продолжить <AppIcon name="arrow" :size="17" /></button></div>
        </form>
        <form v-else-if="step === 2" key="credentials" class="registration-form" novalidate @submit.prevent="next">
          <span class="eyebrow">ДАННЫЕ АККАУНТА</span><h1>Создайте аккаунт</h1><p>Укажите контактные данные и придумайте пароль.</p>
          <div class="field-row"><label>Имя и фамилия<input v-model="profile.name" autocomplete="name" :aria-invalid="!!errors.name" placeholder="Имя и фамилия" /><small v-if="errors.name" class="field-error" role="alert">{{ errors.name }}</small></label><label>Электронная почта<input v-model="profile.email" type="email" autocomplete="email" :aria-invalid="!!errors.email" placeholder="name@example.com" /><small v-if="errors.email" class="field-error" role="alert">{{ errors.email }}</small></label></div>
          <div class="field-row"><label>Пароль<input v-model="password" type="password" autocomplete="new-password" :aria-invalid="!!errors.password" placeholder="Не менее 8 символов" /><small v-if="errors.password" class="field-error" role="alert">{{ errors.password }}</small></label><label>Повторите пароль<input v-model="confirmation" type="password" autocomplete="new-password" :aria-invalid="!!errors.confirmation" placeholder="Повторите пароль" /><small v-if="errors.confirmation" class="field-error" role="alert">{{ errors.confirmation }}</small></label></div>
          <div class="registration-actions"><button class="button quiet" type="button" @click="back"><AppIcon name="back" :size="17" /> Назад</button><button class="button primary" type="submit">Продолжить <AppIcon name="arrow" :size="17" /></button></div>
        </form>
        <form v-else key="profile" class="registration-form" novalidate @submit.prevent="finish">
          <span class="eyebrow">{{ role === 'customer' ? 'О ВАШЕМ БИЗНЕСЕ' : 'ВАШ ОПЫТ' }}</span><h1>{{ role === 'customer' ? 'Расскажите о компании' : 'Расскажите о специализации' }}</h1><p>{{ role === 'customer' ? 'Эти сведения помогут специалистам понять контекст будущих запросов.' : 'Заказчики увидят, какие задачи вы решаете и как работаете.' }}</p>
          <template v-if="role === 'customer'"><div class="field-row"><label>Название компании<input v-model="profile.company" placeholder="Например, Кофе и город" /><small v-if="errors.company" class="field-error" role="alert">{{ errors.company }}</small></label><label>Тип бизнеса<input v-model="profile.businessType" placeholder="Например, сеть кафе" /><small v-if="errors.businessType" class="field-error" role="alert">{{ errors.businessType }}</small></label></div><label>Отрасль<input v-model="profile.industry" placeholder="Например, рестораны и кафе" /><small v-if="errors.industry" class="field-error" role="alert">{{ errors.industry }}</small></label><label>ИНН компании <small>(необязательно — для верификации бизнеса)</small><input v-model="profile.inn" placeholder="10 или 12 цифр" inputmode="numeric" /><small v-if="errors.inn" class="field-error" role="alert">{{ errors.inn }}</small></label><label>Чем занимается компания?<textarea v-model="profile.description" rows="3" placeholder="Продукт, клиенты и масштаб"></textarea><small v-if="errors.description" class="field-error" role="alert">{{ errors.description }}</small></label><label>Какой процесс хотите улучшить?<textarea v-model="profile.process" rows="3" placeholder="Кто участвует и как всё устроено сейчас?"></textarea><small v-if="errors.process" class="field-error" role="alert">{{ errors.process }}</small></label><label>Что сейчас мешает работе?<textarea v-model="profile.challenge" rows="3" placeholder="Главная сложность и её последствия"></textarea><small v-if="errors.challenge" class="field-error" role="alert">{{ errors.challenge }}</small></label><label>Какого результата ожидаете?<textarea v-model="profile.goal" rows="3" placeholder="Что должно измениться для вашей команды?"></textarea><small v-if="errors.goal" class="field-error" role="alert">{{ errors.goal }}</small></label></template>
          <template v-else><label>Специализация<input v-model="profile.specialty" placeholder="Например, AI для клиентского сервиса" /><small v-if="errors.specialty" class="field-error" role="alert">{{ errors.specialty }}</small></label><label>Навыки из каталога<input v-model="profile.tools" placeholder="Python, Go, FastAPI, PostgreSQL, LLM, REST API, Vue.js, API integration" /><small>Перечислите точные названия через запятую — они используются для matching.</small><small v-if="errors.tools" class="field-error" role="alert">{{ errors.tools }}</small></label><label>Какие задачи решаете лучше всего?<textarea v-model="profile.expertise" rows="3" placeholder="Ваша основная экспертиза"></textarea><small v-if="errors.expertise" class="field-error" role="alert">{{ errors.expertise }}</small></label><label>Опыт и проекты<textarea v-model="profile.experience" rows="3" placeholder="Ключевые проекты и результаты"></textarea><small v-if="errors.experience" class="field-error" role="alert">{{ errors.experience }}</small></label><label>Какие проекты вам интересны?<textarea v-model="profile.interests" rows="3" placeholder="Отрасли, задачи и формат работы"></textarea><small v-if="errors.interests" class="field-error" role="alert">{{ errors.interests }}</small></label></template>
          <p v-if="serverError" class="registration-error" role="alert">{{ serverError }}</p>
          <div class="registration-actions"><button class="button quiet" type="button" @click="back"><AppIcon name="back" :size="17" /> Назад</button><button class="button primary" type="submit">Создать профиль <AppIcon name="arrow" :size="17" /></button></div>
        </form>
      </Transition>
    </main>
  </div>
</template>
