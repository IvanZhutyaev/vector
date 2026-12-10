<script setup lang="ts">
import { onMounted, ref } from 'vue'
import StatusCard from '../components/StatusCard.vue'
import { getBackendHealth, getDependencyHealth } from '../services/api'

type CheckState = 'loading' | 'ok' | 'error'

const backendState = ref<CheckState>('loading')
const backendDetail = ref('Запрос к Go Backend…')
const aiState = ref<CheckState>('loading')
const aiDetail = ref('Запрос к AI Core через backend…')

async function checkServices() {
  backendState.value = 'loading'
  aiState.value = 'loading'
  backendDetail.value = 'Запрос к Go Backend…'
  aiDetail.value = 'Запрос к AI Core через backend…'

  try {
    const health = await getBackendHealth()
    backendState.value = 'ok'
    backendDetail.value = `${health.service}: ${health.status}`
  } catch {
    backendState.value = 'error'
    aiState.value = 'error'
    backendDetail.value = 'Backend не отвечает на :8080. Запустите его и проверьте снова.'
    aiDetail.value = 'Проверка AI недоступна, пока молчит backend.'
    return
  }

  try {
    const dependencies = await getDependencyHealth()
    aiState.value = 'ok'
    aiDetail.value = `${dependencies.ai?.service ?? 'ai'}: ${dependencies.ai?.status ?? dependencies.status}`
  } catch {
    aiState.value = 'error'
    aiDetail.value = 'Backend запущен, но AI Core на :8000 не ответил.'
  }
}

onMounted(checkServices)
</script>

<template>
  <main>
    <p class="eyebrow">Хакатон · каркас</p>
    <h1>Вектор</h1>
    <p class="lead">
      Стартовая сборка, чтобы завтра подключить сценарий из полного кейса.
      Анализ бизнес-процессов здесь пока не реализован.
    </p>

    <section class="checks" aria-label="Состояние сервисов">
      <StatusCard title="Backend" :state="backendState" :detail="backendDetail" />
      <StatusCard title="AI Core" :state="aiState" :detail="aiDetail" />
    </section>

    <button type="button" @click="checkServices">Проверить снова</button>

    <p class="note">
      Страница ходит только в Go Backend. Языковую модель и PostgreSQL этот экран не вызывает:
      база поднимается для общего окружения, хранение появится вместе с кейсом.
    </p>
  </main>
</template>
