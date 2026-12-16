<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useWorkspaceStore } from '../stores/workspace'
import { ApiError, hasAuthTokens, platformApi, provisionDemo, saveAuthTokens, type AuthResponse } from '../services/api'
import { company, departments, documents, employees } from '../services/sever'
import type { KnowledgeDocument } from '../services/knowledge'
import AppIcon from './AppIcon.vue'

const portable = import.meta.env.VITE_PITCH === '1'
const stand = import.meta.env.VITE_OFFLINE_STAND === '1'
const enabled = import.meta.env.DEV || stand || import.meta.env.VITE_SEVER_DEMO === '1'
const router = useRouter()
const workspace = enabled ? useWorkspaceStore() : null
const dialog = ref<HTMLDialogElement>()
const busy = ref(false)
const message = ref('')
const error = ref('')
const signedIn = ref(enabled && hasAuthTokens())
let account: AuthResponse | undefined
let companyId = ''
let workloadId = ''
let next = 0
let disposed = false
onMounted(() => {
  if (stand && !signedIn.value && router.currentRoute.value.query.fresh === '1') dialog.value?.showModal()
})
onUnmounted(() => { disposed = true })

async function start() {
  if (!workspace || busy.value || hasAuthTokens()) return
  busy.value = true
  error.value = ''
  try {
    message.value = 'Создаём отдельную компанию…'
    account ??= await platformApi.register({
      email: 'sever-' + crypto.randomUUID() + '@demo.invalid', password: crypto.randomUUID(),
      first_name: 'Анна', last_name: 'Северова', role: 'customer',
    })
    const token = account.tokens.access_token
    if (!companyId) {
      const org = await provisionDemo<{ id: string }>('/companies', token, {
        name: company, industry: 'retail', employee_count: employees,
        description: 'Демонстрационные данные. Розничная сеть с собственным складом и доставкой.',
      })
      companyId = org.id
    }
    for (; next < documents.length && !disposed; next++) {
      message.value = `Индексируем документы · ${next + 1} из ${documents.length}`
      const doc = await provisionDemo<KnowledgeDocument>('/knowledge', token, documents[next])
      if (next === 0) workloadId = doc.id
    }
    if (disposed || hasAuthTokens()) return
    saveAuthTokens(account.tokens)
    workspace.resetSessionState()
    workspace.backendRole = account.user.role
    workspace.companyId = companyId
    Object.assign(workspace.profile, { email: account.user.email, role: 'customer', name: 'Анна Северова', company })
    workspace.registered = true
    signedIn.value = true
    await router.push({ path: '/knowledge', query: { document: workloadId, audit: '1' } })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось подготовить стенд. Проверьте соединение и повторите попытку.'
  } finally { busy.value = false }
}
</script>

<template>
  <button class="text-button profile" @click="dialog?.showModal()">
    {{ employees }} сотрудников · {{ departments.length }} отделов · {{ documents.length }} документов <AppIcon name="arrow" :size="16" />
  </button>
  <p v-if="portable" class="demo-scope">Учебные данные · Расчёты без серверного ИИ</p>
  <dialog ref="dialog" aria-labelledby="sever-title" @cancel="busy && $event.preventDefault()">
    <div class="section-heading">
      <small>Демонстрационная компания</small>
      <button class="icon-button" aria-label="Закрыть" :disabled="busy" @click="dialog?.close()"><AppIcon name="close" /></button>
    </div>
    <h2 id="sever-title">{{ company }}</h2>
    <p>Руководитель выбирает первый пилот автоматизации. Сравните замеры отделов и проверьте, какой срок проверки возврата обещают покупателям.</p>
    <div class="team">
      <div v-for="[name, count] in departments" :key="name">{{ name }} <b>{{ count }}</b></div>
    </div>
    <details>
      <summary>Посмотреть документы · {{ documents.length }}</summary>
      <details v-for="doc in documents" :key="doc.title">
        <summary>{{ doc.title }}</summary>
        <p v-for="part in doc.parts" :key="part.location">{{ part.text }}</p>
      </details>
    </details>
    <template v-if="enabled && !signedIn">
      <p>На стенде появится отдельный аккаунт с вымышленными данными. Доступ действует в этой вкладке до выхода. Данные останутся в базе стенда.</p>
      <button class="button primary" :disabled="busy" aria-live="polite" @click="start">
        {{ busy ? message : error ? 'Продолжить загрузку' : 'Создать «Север» и перейти к аудиту' }}
      </button>
      <p v-if="error" role="alert">{{ error }}</p>
    </template>
    <template v-else-if="stand">
      <p>Откройте чистую копию в новой вкладке. Текущая сессия и данные останутся в этой вкладке.</p>
      <a class="button primary" href="/demo?fresh=1" target="_blank" rel="noopener noreferrer">Новый «Север»</a>
    </template>
    <p v-else-if="enabled">Для новой демокомпании откройте /demo в приватном окне. Текущий аккаунт сохранит свои данные.</p>
  </dialog>
</template>

<style scoped>
.demo-scope { font-size:.8rem; margin:0 }
.profile { margin-top: 3px; min-height:34px; text-align:left; font-size:.9rem }
dialog { width:min(94vw,560px); max-height:90dvh; padding:24px; border:0; border-radius:22px; background:var(--paper); color:inherit }
dialog::backdrop { background:#09163188; backdrop-filter:blur(5px) }
dialog p { line-height:1.55; margin:12px 0 16px; font-size:.93rem }
.team { display:grid; grid-template-columns:repeat(auto-fit,minmax(135px,1fr)); gap:8px; margin-bottom:16px }
.team div { display:flex; justify-content:space-between; padding:12px; border-radius:10px; background:#608dff13; font-size:.85rem }
.team b, summary { color:var(--primary) }
summary { cursor:pointer; padding:8px 0; font-weight:650 }
details details { border-top:1px solid var(--line); font-size:.9rem }
[role=alert] { color:var(--danger) }
</style>
