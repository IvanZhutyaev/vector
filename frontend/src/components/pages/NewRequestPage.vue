<script setup lang="ts">
import LoadingState from '../LoadingState.vue'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import EconomicsPanel from '../EconomicsPanel.vue'
import ProcessFlow from '../ProcessFlow.vue'
import DocumentImport from '../DocumentImport.vue'
import MemoryPicker from '../MemoryPicker.vue'
import ModelTiming from '../ModelTiming.vue'
import AppIcon from '../AppIcon.vue'
import { diagnosticComplete, diagnosticQuestions } from '../../services/diagnostic'
import { money } from '../../utils/labels'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

const isDeveloper = computed(() => workspace.profile.role === 'developer')
const chatInput = ref('')
const chatLog = ref<HTMLElement | null>(null)
const selectedChatId = ref<string | null>(null)
const selectedChat = computed(() => workspace.chatHistory.find(session => session.id === selectedChatId.value))
const chatStage = computed(() => workspace.chatAnswers.length)
const chatComplete = computed(() => workspace.diagnosticCompleted && !platform.chatBusy)
const review = ref<HTMLElement | null>(null)
const starters = [
  { icon: 'support', label: 'Поддержка', text: 'Команда тратит много времени на повторяющиеся вопросы клиентов.' },
  { icon: 'inventory', label: 'Склад', text: 'Мы вручную сверяем остатки на складе и часто находим расхождения.' },
  { icon: 'documents', label: 'Документы', text: 'Сотрудники вручную переносят данные из документов в учётную систему.' },
  { icon: 'sales', label: 'Продажи', text: 'Входящие заявки теряются при передаче между менеджерами.' },
]
function appendContext(text: string) {
  startWith([chatInput.value.trim(), text].filter(Boolean).join('\n'))
}
function startWith(text: string) {
  chatInput.value = text
  document.getElementById('request-chat-answer')?.focus()
}
watch(chatComplete, async ready => {
  if (!ready) return
  await nextTick()
  review.value?.focus({ preventScroll: true })
  review.value?.scrollIntoView({ block: 'start' })
})
const chatMessages = computed(() => {
  const session = selectedChat.value
  const answers = session?.answers || workspace.chatAnswers
  const times = session?.answerTimes || workspace.chatAnswerTimes
  const assistantMessages = session?.assistantMessages || workspace.chatAssistantMessages
  const startedAt = session?.startedAt || workspace.chatStartedAt
  const messages: { from: 'assistant' | 'user'; text: string; time: string }[] = [
    { from: 'assistant', text: diagnosticQuestions[0]!, time: startedAt },
  ]
  answers.forEach((answer, index) => {
    messages.push({ from: 'user', text: answer, time: times[index] || startedAt })
    const reply = assistantMessages[index] || diagnosticQuestions[index + 1]
    if (reply) messages.push({ from: 'assistant', text: reply, time: times[index] || startedAt })
  })
  if (chatComplete.value && !session) {
    messages.push({ from: 'assistant', text: diagnosticComplete, time: workspace.chatStartedAt })
  }
  return messages
})

function chatTime(value: string) {
  return new Date(value).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
}
function chatDate(value: string) {
  return new Date(value).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })
}
function openChat(chatId: string | null) {
  selectedChatId.value = chatId
  void scrollChat()
}
async function scrollChat() {
  await nextTick()
  chatLog.value?.scrollTo({ top: chatLog.value.scrollHeight, behavior: 'smooth' })
}
watch(() => [platform.chatPreview, platform.pendingAnswer, platform.preparingReport], async () => {
  await nextTick()
  if (chatLog.value && !selectedChat.value) chatLog.value.scrollTop = chatLog.value.scrollHeight
})
async function sendChat() {
  const answer = chatInput.value.trim()
  if (!answer || answer.length > 10000 || platform.chatBusy) return
  chatInput.value = ''
  const previous = chatStage.value
  await platform.sendChat(answer)
  if (chatStage.value === previous) chatInput.value = answer
  await scrollChat()
}

onMounted(async () => {
  if (workspace.auditInput && !chatComplete.value && !chatStage.value) {
    chatInput.value = workspace.auditInput
    workspace.auditInput = ''
    await nextTick()
    document.getElementById('request-chat-answer')?.focus()
  }
  platform.syncDraftFromChat()
  await platform.refreshMe()
  await platform.loadWorkspace()
  await platform.restoreDiagnosticDraft()
  await scrollChat()
})
</script>

<template>
  <div class="page-wrap request-builder">
    <div v-if="platform.error && !chatComplete" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
    <LoadingState v-if="platform.isLoading" label="Загружаем данные…" compact/>
    <div v-if="isDeveloper" class="surface empty-block">
      <h2>Страница не найдена</h2>
      <RouterLink class="button primary" to="/dashboard">Вернуться к обзору</RouterLink>
    </div>
    <template v-else>
<div class="page-intro narrow">
<div>
<RouterLink class="back-link" to="/requests">
<AppIcon name="back" :size="17" /> К запросам</RouterLink>
<span class="eyebrow">НОВЫЙ ЗАПРОС</span>
<h1>Расскажите о задаче</h1>
<p>Помощник задаст несколько вопросов и соберёт черновик, который вы проверите перед публикацией.</p>
</div>
</div>
      <div class="request-chat-layout">
        <section class="surface request-chat" aria-label="Диалог о задаче">
          <div class="chat-top">
<span class="chat-avatar">
<AppIcon name="spark" :size="20" />
</span>
<div>
<strong>{{ selectedChat ? selectedChat.title : 'Помощник VECTOR' }}</strong>
<small>{{ selectedChat ? `Опубликовано ${chatDate(selectedChat.startedAt)}` : 'Помогает сформулировать задачу' }}</small>
</div>
<span v-if="!selectedChat" class="chat-progress">Ответы · {{ chatStage }} / {{ platform.chatLimit }}</span>
<template v-if="!selectedChat && chatStage && platform.chatTiming">
  <small v-if="platform.chatTiming.demo">Резервный сценарий без генерации</small>
  <ModelTiming v-else :result="platform.chatTiming" />
</template>
<small v-if="!selectedChat && platform.chatMissing.length" class="chat-missing">Уточнить: {{ platform.chatMissing.join(' · ') }}</small>
</div>
          <div ref="chatLog" class="conversation" aria-live="polite">
<div v-for="(message, index) in chatMessages" :key="index" class="chat-message" :class="message.from">
<span v-if="message.from === 'assistant'" class="chat-avatar small">
<AppIcon name="spark" :size="14" />
</span>
<div class="chat-message-body">
<div class="chat-message-meta">
<strong>{{ message.from === 'assistant' ? 'VECTOR' : 'Вы' }}</strong>
<time :datetime="message.time">{{ chatTime(message.time) }}</time>
</div>
<div class="chat-bubble">
<p>{{ message.text }}</p>
</div>
</div>
</div>
<div v-if="platform.pendingAnswer && !selectedChat" class="chat-message user">
  <div class="chat-message-body"><div class="chat-message-meta"><strong>Вы</strong></div>
    <div class="chat-bubble"><p>{{ platform.pendingAnswer }}</p></div>
  </div>
</div>
<div v-if="platform.chatBusy && !selectedChat" class="chat-message assistant">
<span class="chat-avatar small">
<AppIcon name="spark" :size="14" />
</span>
<div class="chat-message-body">
<div class="chat-message-meta">
<strong>VECTOR</strong>
<span>{{ platform.preparingReport ? 'Составляю отчёт и ТЗ…' : platform.chatPreview ? 'Печатаю…' : 'Анализирую ответ…' }}</span>
</div>
<div v-if="platform.chatPreview" class="chat-bubble"><p>{{ platform.chatPreview }}</p></div>
<div v-else class="chat-bubble chat-typing" role="status" aria-label="Помощник готовит ответ">
<i>
</i>
<i>
</i>
<i>
</i>
</div>
</div>
</div>
</div>
          <div v-if="!platform.chatBusy && !chatStage && !selectedChat && !chatComplete && !chatInput" class="starter-list">
            <button type="button" v-for="example in starters" :key="example.icon" @click="startWith(example.text)">
              <AppIcon :name="example.icon" :size="16" /> {{ example.label }}
            </button>
          </div>
          <div class="chat-sources" v-if="!selectedChat && !chatComplete && !platform.chatBusy && chatStage < platform.chatLimit">
            <RouterLink class="text-button" to="/knowledge"><AppIcon name="documents" /> База знаний</RouterLink>
            <DocumentImport @insert="appendContext" />
            <MemoryPicker v-if="!chatStage && workspace.companyId" :company="workspace.companyId" @insert="appendContext" />
          </div>
          <form v-if="!selectedChat && !chatComplete && chatStage < platform.chatLimit" class="chat-composer" @submit.prevent="sendChat">
<div class="chat-input-wrap">
<label class="sr-only" for="request-chat-answer">Ваш ответ</label>
<textarea id="request-chat-answer" v-model="chatInput" rows="2" maxlength="10000" :disabled="platform.chatBusy" placeholder="Напишите ответ своими словами" @keydown.enter.exact.prevent="sendChat">
</textarea>
<small v-if="chatInput.length > 10000" role="alert">Сократите сообщение до 10 000 символов.</small>
<small v-else>Enter — отправить · Shift+Enter — новая строка</small>
</div>
<button class="button primary" type="submit" :disabled="!chatInput.trim() || chatInput.length > 10000 || platform.chatBusy" aria-label="Отправить сообщение">
<AppIcon name="send" :size="17" />
<span>Отправить</span>
</button>
</form>
          <button v-if="chatStage && !selectedChat && !chatComplete && chatStage < platform.chatLimit" class="text-button chat-finish-link" type="button" :disabled="platform.chatBusy" @click="platform.retryFinishDiagnostic">Сформировать черновик сейчас</button>
          <button v-else-if="chatStage && !selectedChat && !chatComplete" class="button primary" type="button" :disabled="platform.chatBusy" @click="platform.retryFinishDiagnostic">Завершить диагностику <AppIcon name="arrow" :size="17" />
</button>
          <div v-else-if="selectedChat" class="chat-finished">
<AppIcon name="check" :size="18" /> Запрос опубликован. <RouterLink :to="`/request/${selectedChat.requestId}`">Открыть запрос</RouterLink>
</div>
          <div v-else-if="chatComplete" class="chat-finished">
<AppIcon name="check" :size="18" /> Диагностика завершена. Проверьте черновик перед публикацией.</div>
        </section>
        <aside class="surface chat-context">
<span class="eyebrow">ДИАЛОГИ</span>
<h2>История запросов</h2>
<button class="chat-history-item" :class="{ active: !selectedChat }" type="button" @click="openChat(null)">
<strong>Новый запрос</strong>
<small>{{ chatStage ? `В работе · ${chatStage} вопросов отвечено` : 'Начните с описания проблемы' }}</small>
</button>
<button v-for="session in workspace.chatHistory" :key="session.id" class="chat-history-item" :class="{ active: selectedChatId === session.id }" type="button" @click="openChat(session.id)">
<strong>{{ session.title }}</strong>
<small>{{ chatDate(session.startedAt) }}</small>
</button>
<p v-if="!workspace.chatHistory.length" class="chat-history-empty">После публикации запроса его диалог появится здесь.</p>
</aside>
      </div>
      <form v-if="chatComplete && !selectedChat" ref="review" tabindex="-1" class="surface chat-review" @submit.prevent="platform.publish">
<div class="section-heading">
<div>
<span class="eyebrow">ПЕРЕД ПУБЛИКАЦИЕЙ</span>
<h2>Проверьте черновик запроса</h2>
</div>
</div>
<div v-if="platform.diagResult" class="diagnostic-brief">
  <span class="eyebrow"><AppIcon name="spark" :size="17" /> {{ platform.diagResult.demo ? 'Демо · локальный анализ' : 'Результаты диагностики' }}</span>
  <h3>{{ platform.diagResult.proposed_solution }}</h3>
  <p>{{ platform.diagResult.ai_fit }}</p>
  <details>
    <summary>Этапы, риски и оценка</summary>
    <ProcessFlow v-if="platform.diagResult.next_actions?.length" :steps="platform.diagResult.next_actions.map((text: string) => ({text}))" title="План внедрения" />
    <p v-for="risk in platform.diagResult.risks" :key="risk">{{ risk }}</p>
    <p v-for="note in platform.diagResult.limitations" :key="note">{{ note }}</p>
    <p>Срок — {{ platform.draft.timeline || 'уточняется' }} · Бюджет — {{ platform.draft.budget || 'уточняется' }}</p>
    <p v-if="platform.diagResult.economic_assessment?.implementation_cost != null">
      Стоимость внедрения — {{ money(platform.diagResult.economic_assessment.implementation_cost, 'RUB') }}
      <template v-if="platform.diagResult.economic_assessment.payback_months != null"> · окупаемость около {{ platform.diagResult.economic_assessment.payback_months }} мес.</template>
    </p>
    <p>{{ platform.diagResult.task_draft?.estimate_rationale }}</p>
    <p v-for="note in platform.diagResult.economic_assessment?.assumptions" :key="note">{{ note }}</p>
  </details>
</div>
<details class="private-economics">
  <summary>Рассчитать ROI и окупаемость для своей компании</summary>
  <EconomicsPanel :key="workspace.diagnosticId" :implementation="platform.diagResult?.economic_assessment?.implementation_cost" />
</details>
<div class="chat-review-fields">
<label>Название запроса <input v-model="platform.draft.title" required maxlength="100" />
</label>
<label>Что сейчас не работает? <textarea v-model="platform.draft.problem" required rows="3">
</textarea>
</label>
<label>Как устроен процесс сейчас? <textarea v-model="platform.draft.process" required rows="3">
</textarea>
</label>
<label>Ожидаемый результат <textarea v-model="platform.draft.outcome" required rows="3">
</textarea>
</label>
<label>Направление <select v-model="platform.draft.category">
<option>Клиентский сервис</option>
<option>Продажи</option>
<option>Операции</option>
<option>Другое</option>
</select>
</label>
<label class="check-line">
<input v-model="platform.draft.isMicrotask" type="checkbox" /> Микрозадача для начинающего специалиста (ограниченный объём, возможен наставник)</label>
<div class="content-block">
<span>НАВЫКИ ИСПОЛНИТЕЛЯ</span>
<small>Оставьте только обязательные навыки. Чем их меньше, тем шире выбор специалистов.</small>
<div class="tag-row">
  <label v-for="skill in platform.availableSkills" :key="skill.skill_id" class="check-line">
    <input v-model="platform.requiredSkills" type="checkbox" :value="skill.skill_id" /> {{ skill.name }}
  </label>
</div>
</div>
<div class="content-block">
<span>KPI ДЛЯ БУДУЩЕГО ПИЛОТА</span>
<div v-for="(kpi, kpiIndex) in platform.kpiRows" :key="kpiIndex" class="field-row">
<label>Название KPI <input v-model="kpi.name" placeholder="Например, время ответа" />
</label>
<label>Ед. изм. <input v-model="kpi.unit" placeholder="минуты, %, шт." />
</label>
<label>Базовое значение <input v-model="kpi.baseline" type="number" step="any" placeholder="Необязательно" />
</label>
<label>Целевое значение <input v-model="kpi.target" type="number" step="any" placeholder="Обязательно" />
</label>
<label>Направление <select v-model="kpi.direction">
<option value="increase">Рост</option>
<option value="decrease">Снижение</option>
</select>
</label>
<label>Как измерять <input v-model="kpi.method" placeholder="Например, по журналу CRM" /></label>
<button class="button quiet" type="button" @click="platform.kpiRows.splice(kpiIndex, 1)">Удалить</button>
</div>
<button class="button quiet" type="button" @click="platform.addKpiRow">Добавить KPI</button>
<small>Для запуска пилота у каждого KPI нужны название, единица измерения и целевое значение.</small>
</div>
</div>
<div v-if="platform.error" class="field-error" role="alert">{{ platform.error }}</div>
<div class="form-actions">
<RouterLink class="button quiet" to="/requests">Вернуться к запросам</RouterLink>
<button class="button primary" type="submit" :disabled="platform.isLoading || platform.publishing">{{ platform.publishing ? 'Публикация…' : 'Опубликовать задачу' }} <AppIcon name="arrow" :size="17" />
</button>
</div>
</form>
    </template>
  </div>
</template>
