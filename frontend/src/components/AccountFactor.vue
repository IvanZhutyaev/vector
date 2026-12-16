<script setup lang="ts">
import { ref } from 'vue'
import { apiRequest } from '../services/api'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ enabled:boolean }>()
const emit = defineEmits<{ changed:[enabled:boolean] }>()
const setup = ref<{secret:string; recovery:string}>()
const password = ref('')
const code = ref('')
const stored = ref(false)
const busy = ref(false)
const error = ref('')
const message = ref('')

function reset() {
  setup.value = undefined
  password.value = code.value = error.value = ''
  stored.value = false
}

async function submit() {
  if (busy.value) return
  const action = props.enabled ? 'disable' : setup.value ? 'confirm' : 'setup'
  busy.value = true
  error.value = message.value = ''
  try {
    const data = await apiRequest<{secret:string; recovery:string; enabled:boolean}>('/auth/factor', {
      method:'POST', body:JSON.stringify({action, password:password.value, code:code.value}),
    })
    reset()
    if (action === 'setup') setup.value = data
    else {
      emit('changed',data.enabled)
      message.value = 'Защита обновлена. Остальные сеансы завершены.'
    }
  } catch (e) {
    code.value = ''
    error.value = e instanceof Error ? e.message : 'Повторите попытку.'
  } finally { busy.value = false }
}
</script>

<template>
  <form class="surface" @submit.prevent="submit">
    <h2><AppIcon name="lock"/> Двухфакторный вход</h2>
    <p v-if="enabled">Защита включена. Для отключения введите пароль и новый код из приложения.</p>
    <p v-else-if="!setup">После пароля понадобится одноразовый код из приложения-аутентификатора.</p>
    <label v-if="!setup">Текущий пароль
      <input v-model="password" type="password" autocomplete="current-password" required>
    </label>
    <template v-else>
      <p>В течение 10 минут добавьте ключ в приложение. Выберите код по времени, 6 цифр, SHA-1, 30 секунд.</p>
      <label>Ключ приложения<code>{{ setup.secret }}</code></label>
      <label>Одноразовый резервный код<code>{{ setup.recovery }}</code></label>
      <p>Резервный код заменяет код приложения при входе и отключает второй фактор. Сохраните его отдельно от пароля.</p>
      <label class="check"><input v-model="stored" type="checkbox" required> Резервный код сохранён</label>
    </template>
    <label v-if="setup || enabled">Код приложения
      <input v-model="code" autocomplete="one-time-code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" required>
    </label>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="message" role="status">{{ message }}</p>
    <div class="actions">
      <button type="submit" class="button primary" :disabled="busy">{{ enabled?'Отключить защиту':setup?'Подтвердить код':'Настроить защиту' }}</button>
      <button v-if="setup" type="button" class="text-button" :disabled="busy" @click="reset">Отменить</button>
    </div>
  </form>
</template>

<style scoped>
form {display:grid;align-content:start;gap:15px}
code {display:block;user-select:all;overflow-wrap:anywhere;padding:12px;background:var(--tint);border-radius:10px}
.check,.actions,h2 {display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.check input {width:20px;min-height:20px}
[role=alert] {color:var(--danger)}
</style>
