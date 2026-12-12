<script setup lang="ts">
import { reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { ApiError, hasAuthTokens, platformApi, saveAuthTokens } from '../services/api'
import { useWorkspaceStore } from '../stores/workspace'

const workspace = useWorkspaceStore()
const router = useRouter()
const credentials = reactive({ email: '', password: '' })
const serverError = ref('')
const fieldErrors = reactive<Record<string, string>>({})
const busy = ref(false)

function validate() {
  for (const key of Object.keys(fieldErrors)) delete fieldErrors[key]
  if (!credentials.email.trim()) fieldErrors.email = 'Укажите электронную почту.'
  else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(credentials.email.trim())) fieldErrors.email = 'Введите адрес в формате name@example.com.'
  if (!credentials.password) fieldErrors.password = 'Введите пароль.'
  return !Object.keys(fieldErrors).length
}

async function submit() {
  if (!validate() || busy.value) return
  busy.value = true
  serverError.value = ''
  try {
    const auth = await platformApi.login({
      email: credentials.email.trim(),
      password: credentials.password,
    })
    saveAuthTokens(auth.tokens)
    workspace.backendRole = auth.user.role
    workspace.profile.email = auth.user.email
    workspace.profile.role = auth.user.role === 'executor' ? 'developer' : 'customer'
    const nameParts = (auth.user as { first_name?: string; last_name?: string })
    workspace.profile.name = [nameParts.first_name, nameParts.last_name].filter(Boolean).join(' ')
    if (!hasAuthTokens()) throw new Error('Сервер не вернул токены сессии.')
    workspace.registered = true
    credentials.password = ''
    router.replace('/dashboard')
  } catch (error) {
    serverError.value = error instanceof ApiError
      ? error.message
      : error instanceof Error
        ? error.message
        : 'Не удалось войти. Проверьте соединение и попробуйте снова.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="registration">
    <aside class="registration-aside"><span class="registration-brand">вектор<span>.</span></span><div><span class="eyebrow">СНОВА В «ВЕКТОРЕ»</span><h2>Продолжите с того места, где остановились.</h2><p>Войдите в аккаунт, чтобы увидеть свои задачи, пилоты и подборки исполнителей.</p></div><small>Понятные задачи. Проверяемый результат.</small></aside>
    <main class="registration-main">
      <div class="registration-top"><span>Вход в аккаунт</span><span>Шаг 1 из 1</span></div>
      <div class="registration-progress" role="progressbar" aria-valuenow="1" aria-valuemin="1" aria-valuemax="1" aria-label="Вход в аккаунт"><span style="width: 100%"></span></div>
      <form class="registration-form" novalidate @submit.prevent="submit">
        <span class="eyebrow">ВАШИ ДАННЫЕ</span><h1>Войдите в аккаунт</h1><p>Укажите почту и пароль, с которыми вы регистрировались.</p>
        <label>Электронная почта<input v-model="credentials.email" type="email" autocomplete="email" :aria-invalid="!!fieldErrors.email" placeholder="name@example.com" /><small v-if="fieldErrors.email" class="field-error" role="alert">{{ fieldErrors.email }}</small></label>
        <label>Пароль<input v-model="credentials.password" type="password" autocomplete="current-password" :aria-invalid="!!fieldErrors.password" placeholder="Ваш пароль" /><small v-if="fieldErrors.password" class="field-error" role="alert">{{ fieldErrors.password }}</small></label>
        <p v-if="serverError" class="registration-error" role="alert">{{ serverError }}</p>
        <div class="registration-actions"><RouterLink class="button quiet" to="/register"><AppIcon name="back" :size="17" /> Регистрация</RouterLink><button class="button primary" type="submit" :disabled="busy">{{ busy ? 'Входим…' : 'Войти' }} <AppIcon name="arrow" :size="17" /></button></div>
      </form>
    </main>
  </div>
</template>
