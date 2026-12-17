<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useWorkspaceStore, type Proposal } from '../stores/workspace'
import { usePlatformStore } from '../stores/platform'
import { money } from '../utils/labels'

const props = defineProps<{ proposals: Proposal[]; currency?: string; isDeveloper: boolean }>()
const workspace = useWorkspaceStore()
const platform = usePlatformStore()
const chats = computed(() => props.proposals.filter(p => ['accepted', 'selected'].includes(p.status)))
const recipient = ref('')
const chatMatch = computed(() =>
  chats.value.find(p => p.status === 'selected') ??
  chats.value.find(p => p.matchId === recipient.value) ??
  chats.value[0],
)
const ownSenderRole = computed(() => props.isDeveloper ? 'executor' : 'customer')
const drafts = ref<Record<string, string>>({})
const chatInput = computed({
  get: () => drafts.value[chatMatch.value?.matchId ?? ''] ?? '',
  set: (value: string) => { if (chatMatch.value) drafts.value[chatMatch.value.matchId] = value },
})
let chatPoll: number | undefined

async function sendChatMessage() {
  const id = chatMatch.value?.matchId
  const text = chatInput.value.trim()
  if (!id || id !== platform.matchChatMatchId || !text) return
  if (await platform.sendMatchChat(text)) drafts.value[id] = ''
}

watch(() => chatMatch.value?.matchId, id => {
  if (id) void platform.openMatchChat(id)
  else void platform.closeMatchChat()
}, { immediate: true })

onMounted(() => {
  chatPoll = window.setInterval(() => {
    if (platform.matchChatMatchId && !platform.matchChatLoading) void platform.refreshMatchChat()
  }, 15_000)
})
onUnmounted(() => {
  window.clearInterval(chatPoll)
  void platform.closeMatchChat()
})
</script>

<template>
  <section v-if="chatMatch" class="surface content-section match-chat-section">
    <div class="section-heading">
      <div>
        <span class="eyebrow">ПЕРЕПИСКА</span>
        <h2>{{ isDeveloper ? 'Чат с заказчиком' : 'Чат с исполнителем' }}</h2>
      </div>
    </div>
    <label v-if="!isDeveloper">Собеседник
      <select :value="chatMatch.matchId" @change="recipient = ($event.target as HTMLSelectElement).value">
        <option v-for="(p, i) in chats" :key="p.id" :value="p.matchId">{{ i + 1 }} · {{ workspace.developerFor(p.developerId).name }} · {{ p.offer ? money(p.offer.amount, currency) : 'без предложения' }}</option>
      </select>
    </label>
    <div class="conversation match-conversation" :key="chatMatch.matchId">
      <p v-if="platform.matchChatLoading && !platform.matchMessages.length" class="demo-note">Загружаем сообщения…</p>
      <p v-else-if="!platform.matchMessages.length" class="demo-note">Сообщений пока нет — обсудите детали задачи, стоимость и сроки пилота.</p>
      <div v-for="message in platform.matchMessages" :key="message.id" class="chat-message" :class="{ user: message.sender_role === ownSenderRole }">
        <div class="chat-message-body">
          <div class="chat-message-meta">
            <strong>{{ message.sender_name || 'Участник' }}</strong>
            <time :datetime="message.created_at">{{ new Date(message.created_at).toLocaleString('ru-RU') }}</time>
          </div>
          <div class="chat-bubble"><p>{{ message.content }}</p></div>
        </div>
      </div>
    </div>
    <form class="chat-composer" @submit.prevent="sendChatMessage">
      <div class="chat-input-wrap">
        <textarea v-model="chatInput" rows="2" placeholder="Напишите сообщение…" :disabled="platform.matchChatSending"></textarea>
      </div>
      <button class="button primary" type="submit" :disabled="platform.matchChatSending || !chatInput.trim()">Отправить</button>
    </form>
  </section>
</template>
