<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { platformApi, type ApiDiagnostic } from '../services/api'
import { companyHistory, contextText } from '../services/memory'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ company: string }>()
const emit = defineEmits<{ insert: [text: string] }>()
const items = ref<ApiDiagnostic[]>([])
const history = computed(() => companyHistory(items.value, props.company))
const opened = ref<HTMLDialogElement>()
const selected = ref('')
const current = computed(() => history.value.find(record => record.id === selected.value) ?? history.value[0])
onMounted(async () => { items.value = await platformApi.listDiagnostics().catch(() => []) })
</script>
<template>
  <template v-if="current">
    <button class="text-button" type="button" @click="opened?.showModal()">
      <AppIcon name="clock" :size="16" /> Из прошлой диагностики
    </button>
    <dialog ref="opened" class="context-dialog" aria-label="Память диагностики">
      <header><h2>Память диагностики</h2><button class="icon-button" aria-label="Закрыть" @click="opened?.close()"><AppIcon name="close" /></button></header>
      <label>Завершённый разбор
        <select :value="current.id" @change="selected = ($event.target as HTMLSelectElement).value">
          <option v-for="item in history" :key="item.id" :value="item.id">{{ item.date ? new Date(item.date).toLocaleDateString('ru-RU') : '' }} · {{ item.title }}</option>
        </select>
      </label>
      <p class="demo-note-box">{{ contextText(current.facts) }}</p>
      <p>Проверьте, актуальны ли эти данные. Текст можно изменить перед отправкой.</p>
      <button class="button primary" @click="emit('insert', contextText(current.facts)); opened?.close()">Вставить в сообщение <AppIcon name="arrow" :size="16" /></button>
    </dialog>
  </template>
</template>
