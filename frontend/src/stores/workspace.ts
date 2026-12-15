import { defineStore } from 'pinia'
import { reactive, ref, watch } from 'vue'
import { hasAuthTokens, platformApi, type ApiMatchDetails, type ApiOffer, type ApiKPI } from '../services/api'

export type Role = 'customer' | 'developer'
export type ProposalStatus = 'pending' | 'accepted' | 'declined' | 'selected'
export type Request = {
  state?: string
  deadline?: string
  currency?: string
  kpis?: ApiKPI[]
  id: string
  companyId: string
  title: string
  company: string
  industry: string
  category: string
  problem: string
  outcome: string
  process: string
  budget: string
  timeline: string
  status: 'draft' | 'open' | 'review' | 'selected' | 'cancelled'
  posted: string
  tags: string[]
}
export type Proposal = {
  offer?: ApiOffer
  id: string
  matchId: string
  evidence?: ApiMatchDetails
  requestId: string
  developerId: string
  approach: string
  outcome: string
  duration: string
  price: string
  status: ProposalStatus
}
export type Developer = {
  id: string
  name: string
  title: string
  location: string
  experience: string
  bio: string
  skills: string[]
  initials: string
  color: string
  memberSince?: string
}
export type Profile = {
  role: Role
  name: string
  email: string
  company: string
  industry: string
  businessType: string
  description: string
  process: string
  challenge: string
  goal: string
  specialty: string
  tools: string
  expertise: string
  experience: string
  interests: string
  inn: string
}
export type ChatSession = {
  id: string
  requestId: string
  title: string
  startedAt: string
  answers: string[]
  answerTimes: string[]
  assistantMessages: string[]
}
type PersistedState = {
  registered: boolean
  backendRole: string
  profile: Profile
  companyId: string
  executorProfileId: string
  declined: string[]
  saved: string[]
  chatAnswers: string[]
  chatAnswerTimes: string[]
  chatAssistantMessages: string[]
  chatStartedAt: string
  diagnosticId: string
  diagnosticCompleted: boolean
  diagnosticKpis: Array<Record<string, unknown>>
  chatHistory: ChatSession[]
}

const defaultProfile: Profile = {
  role: 'customer',
  name: '',
  email: '',
  company: '',
  industry: '',
  businessType: '',
  description: '',
  process: '',
  challenge: '',
  goal: '',
  specialty: '',
  tools: '',
  expertise: '',
  experience: '',
  interests: '',
  inn: '',
}

function restore(): PersistedState {
  const empty = (): PersistedState => ({
    registered: false,
    backendRole: '',
    profile: { ...defaultProfile },
    companyId: '',
    executorProfileId: '',
    declined: [],
    saved: [],
    chatAnswers: [],
    chatAnswerTimes: [],
    chatAssistantMessages: [],
    chatStartedAt: new Date().toISOString(),
    diagnosticId: '',
    diagnosticCompleted: false,
    diagnosticKpis: [],
    chatHistory: [],
  })
  try {
    const raw = sessionStorage.getItem('vector-workspace-v2')
    if (!raw) return empty()
    const data = JSON.parse(raw)
    return {
      ...empty(),
      registered: Boolean(data.registered && hasAuthTokens()),
      backendRole: data.backendRole || '',
      // Роль берём из backendRole (роль на сервере), а не из сохранённого
      // profile.role — они могли разойтись (например, при старом баге
      // регистрации), и до гидратации UI показывал чужую роль.
      profile: {
        ...defaultProfile,
        ...data.profile,
        role: data.backendRole === 'executor' ? 'developer' : 'customer',
      },
      companyId: data.companyId || '',
      executorProfileId: data.executorProfileId || '',
      declined: data.declined || [],
      saved: data.saved || [],
      chatAnswers: Array.isArray(data.chatAnswers) ? data.chatAnswers : [],
      chatAnswerTimes: Array.isArray(data.chatAnswerTimes) ? data.chatAnswerTimes : [],
      chatAssistantMessages: Array.isArray(data.chatAssistantMessages) ? data.chatAssistantMessages : [],
      chatStartedAt: data.chatStartedAt || new Date().toISOString(),
      diagnosticId: data.diagnosticId || '',
      diagnosticCompleted: Boolean(data.diagnosticCompleted),
      diagnosticKpis: Array.isArray(data.diagnosticKpis) ? data.diagnosticKpis : [],
      chatHistory: Array.isArray(data.chatHistory) ? data.chatHistory : [],
    }
  } catch {
    return empty()
  }
}

export const useWorkspaceStore = defineStore('workspace', () => {
  const initial = restore()
  const registered = ref(initial.registered)
  const backendRole = ref(initial.backendRole)
  const profile = ref<Profile>({ ...initial.profile })
  const companyId = ref(initial.companyId)
  const executorProfileId = ref(initial.executorProfileId)
  const requests = ref<Request[]>([])
  const proposals = ref<Proposal[]>([])
  const declined = ref<string[]>(initial.declined)
  const saved = ref<string[]>(initial.saved)
  const chatAnswers = ref<string[]>(initial.chatAnswers)
  const chatAnswerTimes = ref<string[]>(initial.chatAnswerTimes)
  const chatAssistantMessages = ref<string[]>(initial.chatAssistantMessages)
  const chatStartedAt = ref(initial.chatStartedAt)
  const diagnosticId = ref(initial.diagnosticId)
  const diagnosticCompleted = ref(initial.diagnosticCompleted)
  const diagnosticKpis = ref<Array<Record<string, unknown>>>(initial.diagnosticKpis)
  const chatHistory = ref<ChatSession[]>(initial.chatHistory)
  const toast = ref('')
  // One-time handoff to the composer, deliberately outside persisted workspace state.
  const auditInput = ref('')

  const catalog = reactive({ developers: [] as Developer[] })

  watch(
    [registered, backendRole, profile, companyId, executorProfileId, declined, saved, chatAnswers, chatAnswerTimes, chatAssistantMessages, chatStartedAt, diagnosticId, diagnosticCompleted, diagnosticKpis, chatHistory],
    () => {
      const data: PersistedState = {
        registered: registered.value,
        backendRole: backendRole.value,
        profile: profile.value,
        companyId: companyId.value,
        executorProfileId: executorProfileId.value,
        declined: declined.value,
        saved: saved.value,
        chatAnswers: chatAnswers.value,
        chatAnswerTimes: chatAnswerTimes.value,
        chatAssistantMessages: chatAssistantMessages.value,
        chatStartedAt: chatStartedAt.value,
        diagnosticId: diagnosticId.value,
        diagnosticCompleted: diagnosticCompleted.value,
        diagnosticKpis: diagnosticKpis.value,
        chatHistory: chatHistory.value,
      }
      sessionStorage.setItem('vector-workspace-v2', JSON.stringify(data))
    },
    { deep: true },
  )

  function notify(message: string) {
    toast.value = message
    window.setTimeout(() => {
      if (toast.value === message) toast.value = ''
    }, 4000)
  }

  // Сбрасывает состояние, привязанное к конкретному аккаунту: companyId,
  // diagnosticId и черновик чата принадлежат пользователю — при смене
  // аккаунта их нужно очистить, иначе backend отвечает 403.
  function resetSessionState() {
    requests.value = []
    proposals.value = []
    auditInput.value = ''
    companyId.value = ''
    executorProfileId.value = ''
    diagnosticId.value = ''
    diagnosticCompleted.value = false
    diagnosticKpis.value = []
    chatAnswers.value = []
    chatAnswerTimes.value = []
    chatAssistantMessages.value = []
    chatStartedAt.value = new Date().toISOString()
    chatHistory.value = []
    declined.value = []
  }

  async function logout() {
    try {
      await platformApi.logout()
    } catch {
      // Выход локальный: даже если запрос не дошёл, сессию сбрасываем.
    }
    sessionStorage.removeItem('vector-workspace-v2')
    window.location.href = '/login'
  }

  function developerFor(id: string): Developer {
    return (
      catalog.developers.find(developer => developer.id === id) || {
        id,
        name: 'Исполнитель',
        title: 'Профиль специалиста',
        location: '',
        experience: 'Опыт не указан',
        bio: '',
        skills: [],
        initials: 'И',
        color: 'sage',
      }
    )
  }

  return {
    auditInput,
    registered,
    backendRole,
    profile,
    companyId,
    executorProfileId,
    requests,
    proposals,
    declined,
    saved,
    chatAnswers,
    chatAnswerTimes,
    chatAssistantMessages,
    chatStartedAt,
    diagnosticId,
    diagnosticCompleted,
    diagnosticKpis,
    chatHistory,
    toast,
    catalog,
    notify,
    logout,
    resetSessionState,
    developerFor,
  }
})
