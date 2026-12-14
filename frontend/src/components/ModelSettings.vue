<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { apiRequest } from '../services/api'

type Catalog = { mode: 'configured' | 'local'; models: string[]; active: string; selection: string; reader?: string }
const catalog = ref<Catalog>()
const selected = ref('auto')
const busy = ref(false)
const message = ref('')

async function update(save = false) {
  busy.value = true
  message.value = ''
  try {
    catalog.value = await apiRequest<Catalog>('/admin/models', save
      ? { method: 'POST', body: JSON.stringify({ model: selected.value }) }
      : {})
    selected.value = catalog.value.selection
    if (save) message.value = 'Выбор применён для новых запросов.'
  } catch {
    message.value = 'Не удалось получить настройки. Проверьте ИИ-сервис и обновите список.'
  } finally {
    busy.value = false
  }
}
onMounted(() => update())
</script>

<template>
  <section class="surface model-settings">
    <header>
      <h2>ИИ-ядро</h2>
      <button class="text-button" :disabled="busy" @click="update()">Обновить список</button>
    </header>
    <template v-if="catalog?.mode === 'local'">
      <strong>Модель для новых запросов · {{ catalog.active || 'Недоступна' }}</strong>
      <form @submit.prevent="update(true)">
        <select v-model="selected" aria-label="Локальная модель" :disabled="busy">
          <option value="auto">Автовыбор по ресурсам сервера</option>
          <option v-for="name in catalog.models" :key="name" :value="name">{{ name }}</option>
        </select>
        <button class="button primary" :disabled="busy || !selected || selected === catalog.selection">Применить</button>
      </form>
      <small v-if="!catalog.active">Проверьте запуск llama.cpp и наличие весов. При сбое генерации доступны расчёты и выдержки.</small>
      <small>Настройка действует для всех компаний на этом сервере до перезапуска API. Первый ответ после смены модели может занять больше времени.</small>
    </template>
    <template v-else-if="catalog">
      <strong>Диагностика · {{ catalog.active === 'mock' ? 'Демонстрационный режим' : catalog.active }}</strong>
      <span>Документы и копилот · {{ catalog.reader || 'Расчёты и выдержки' }}</span>
      <small>Провайдер задан конфигурацией сервера. Выбор весов доступен в локальном режиме.</small>
    </template>
    <small v-if="busy || message" role="status">{{ busy ? 'Проверяю модели…' : message }}</small>
  </section>
</template>

<style scoped>
.model-settings { display: grid; gap: 12px; padding: 22px; margin-block: 16px; overflow-wrap: anywhere }
header, form { display: flex; align-items: center; flex-wrap: wrap; gap: 12px }
header { justify-content: space-between }
select { min-width: 0; width: min(100%, 340px) }
small { color: var(--muted); line-height: 1.5 }
</style>
