<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import { format, type Scenario } from '../services/demo'
import { matchProcess, readInputs, type Inputs } from '../services/description'

const props = defineProps<{ catalog: Scenario[] }>()
const emit = defineEmits<{ apply: [id: string, values: Inputs] }>()
const modal = ref<HTMLDialogElement>()
const text = ref('')
const example = 'Вручную вводим 800 счетов в месяц. По 15 минут на каждый. Хотим сократить время на 40%.'
const match = computed(() => matchProcess(text.value, props.catalog))
const inputs = computed(() => readInputs(text.value))
function apply() {
  if (!match.value) return
  modal.value?.close()
  emit('apply', match.value.id, inputs.value)
}
</script>

<template>
  <button class="describe" @click="modal?.showModal()"><AppIcon name="spark" :size="18" /> Описать задачу</button>
  <dialog ref="modal" aria-labelledby="quick-title" @close="text = ''">
    <div class="dialog-top">
      <h2 id="quick-title">Быстрая диагностика</h2>
      <button class="icon-button" aria-label="Закрыть" @click="modal?.close()"><AppIcon name="close" /></button>
    </div>
    <p>Подберём один из четырёх примеров по ключевым словам. Текст останется в браузере.</p>
    <label>На что уходит время?
      <textarea v-model="text" autofocus maxlength="600" rows="4" :placeholder="example"></textarea>
    </label>
    <button class="text-button" @click="text = example">Заполнить пример</button>
    <div aria-live="polite">
      <div v-if="match" class="demo-note-box">
        <b>{{ match.label }} · {{ match.title }}</b>
        {{ match.solution }}
        <ul>
          <li>Операций в месяц — {{ format(inputs.volume ?? match.volume) }} {{ inputs.volume == null ? '(из расчёта)' : '(из текста)' }}</li>
          <li>Минут на операцию — {{ inputs.minutes ?? match.minutes }} {{ inputs.minutes == null ? '(из расчёта)' : '(из текста)' }}</li>
          <li>Сокращение времени — {{ inputs.reduction ?? match.reduction }}% {{ inputs.reduction == null ? '(из расчёта)' : '(из текста)' }}</li>
        </ul>
        <small>Проверьте значения. Если число не распознано, сохраняется текущий параметр процесса.</small>
      </div>
      <p v-else-if="text.trim()">Уточните один процесс, например сверку остатков на складе, ввод счетов, обработку заявок или ответы на вопросы клиентов.</p>
    </div>
    <button class="button primary" :disabled="!match" @click="apply">Применить к расчёту <AppIcon name="arrow" /></button>
  </dialog>
</template>

<style scoped>
.describe, .dialog-top { display: flex; align-items: center; gap: 7px }
.describe { background: var(--paper); color: var(--primary); font-weight: 720; font-size: .88rem; border-radius: 13px; border: 1px solid var(--line); padding: 11px 16px }
.describe:hover { border-color: currentColor }
.dialog-top { justify-content: space-between }
dialog { background: var(--paper); border: 1px solid var(--line); color: var(--ink); width: min(94%,530px); border-radius: 22px; padding: var(--space); max-height: 92dvh; overscroll-behavior: contain }
dialog::backdrop { background: #0e193485; backdrop-filter: blur(4px) }
dialog p, ul { font-size: .9rem; margin-block: 10px 18px }
ul { padding-left: 18px; margin-bottom: 8px }
textarea { resize: vertical; font-size: .92rem }
.button { width: 100%; margin-top: 16px }
.button:disabled { opacity: .6 }
@media (max-width: 630px) {
  .describe { font-size: .81rem; padding: 9px 10px }
  .describe svg { display: none }
}
</style>
