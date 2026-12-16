<script setup lang="ts">
import { reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { ApiError, hasAuthTokens, platformApi, saveAuthTokens } from '../services/api'
import { useWorkspaceStore } from '../stores/workspace'

const workspace = useWorkspaceStore()
const router = useRouter()
const credentials = reactive({ email: '', password: '' })
const challenge = ref(false)
const code = ref('')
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
      code: code.value.trim(),
    })
    saveAuthTokens(auth.tokens)
    // Смена аккаунта: сбрасываем companyId/diagnosticId/черновик чата,
    // сохранённые от предыдущего пользователя в этой вкладке.
    if (workspace.profile.email && workspace.profile.email !== auth.user.email) {
      workspace.resetSessionState()
    }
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
    if (error instanceof ApiError && error.code === 'FACTOR_REQUIRED') {
      challenge.value = true
      code.value = ''
    }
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
  <div class="registration sign-in">
    <aside class="registration-aside">
      <span class="registration-brand">вектор<span>.</span></span>
      <div class="optic" aria-hidden="true">
        <img src="../assets/prism.webp" width="1536" height="1024" alt="" fetchpriority="high" />
      </div>
      <div><h2>От задачи до пилота</h2><p>Оцените эффект автоматизации, подберите специалиста и проверьте результат на своих данных.</p></div>
    </aside>
    <main class="registration-main">
      <form class="registration-form" novalidate @submit.prevent="submit">
        <h1>Войдите в аккаунт</h1><p>Укажите почту и пароль, с которыми вы регистрировались.</p>
        <label>Электронная почта<span class="credential"><AppIcon name="mail" /><input v-model="credentials.email" type="email" autocomplete="email" :aria-invalid="!!fieldErrors.email" placeholder="name@example.com" /></span><small v-if="fieldErrors.email" class="field-error" role="alert">{{ fieldErrors.email }}</small></label>
        <label>Пароль<span class="credential"><AppIcon name="lock" /><input v-model="credentials.password" type="password" autocomplete="current-password" :aria-invalid="!!fieldErrors.password" placeholder="Ваш пароль" /></span><small v-if="fieldErrors.password" class="field-error" role="alert">{{ fieldErrors.password }}</small></label>
        <label v-if="challenge">Код подтверждения
          <input v-model="code" autocomplete="one-time-code" placeholder="6 цифр или резервный код" maxlength="64" />
          <small>Вход с резервным кодом отключает второй фактор и завершает другие сеансы. После входа настройте его заново.</small>
        </label>
        <p v-if="serverError" class="registration-error" role="alert">{{ serverError }}</p>
        <div class="registration-actions">
          <button class="button primary" type="submit" :disabled="busy">{{ busy ? 'Входим…' : 'Войти' }} <AppIcon name="arrow" :size="17" /></button>
          <RouterLink class="button quiet" to="/demo"><AppIcon name="spark" :size="18" /> Открыть демо без регистрации</RouterLink>
          <div class="register-link">Нет аккаунта? <RouterLink to="/register">Регистрация</RouterLink></div>
        </div>
      </form>
    </main>
  </div>
</template>
