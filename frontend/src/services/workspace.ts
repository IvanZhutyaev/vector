import { reactive, watch } from 'vue'
import { hasAuthTokens } from './api'

export type Role = 'customer' | 'developer'
export type ProposalStatus = 'pending' | 'accepted' | 'declined' | 'selected'
export type Request = {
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
  status: 'open' | 'review' | 'selected'
  posted: string
  tags: string[]
}
export type Proposal = {
  id: string
  matchId: string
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
type State = {
  registered: boolean
  backendRole: string
  profile: Profile
  companyId: string
  executorProfileId: string
  requests: Request[]
  proposals: Proposal[]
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
  toast: string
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
}

function restore(): State {
  try {
    const raw = localStorage.getItem('vector-workspace-v2')
    if (raw) {
      const data = JSON.parse(raw)
      return {
        registered: Boolean(data.registered && hasAuthTokens()),
        backendRole: data.backendRole || '',
        profile: { ...defaultProfile, ...data.profile },
        companyId: data.companyId || '',
        executorProfileId: data.executorProfileId || '',
        requests: [],
        proposals: [],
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
        toast: '',
      }
    }
  } catch {
    // Use empty workspace data when previous browser storage is invalid.
  }
  return {
    registered: false,
    backendRole: '',
    profile: { ...defaultProfile },
    companyId: '',
    executorProfileId: '',
    requests: [],
    proposals: [],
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
    toast: '',
  }
}

export const workspace = reactive<State>(restore())
watch(
  workspace,
  () =>
    localStorage.setItem(
      'vector-workspace-v2',
      JSON.stringify({
        registered: workspace.registered,
        backendRole: workspace.backendRole,
        profile: workspace.profile,
        companyId: workspace.companyId,
        executorProfileId: workspace.executorProfileId,
        declined: workspace.declined,
        saved: workspace.saved,
        chatAnswers: workspace.chatAnswers,
        chatAnswerTimes: workspace.chatAnswerTimes,
        chatAssistantMessages: workspace.chatAssistantMessages,
        chatStartedAt: workspace.chatStartedAt,
        diagnosticId: workspace.diagnosticId,
        diagnosticCompleted: workspace.diagnosticCompleted,
        diagnosticKpis: workspace.diagnosticKpis,
        chatHistory: workspace.chatHistory,
      }),
    ),
  { deep: true },
)

export const catalog = reactive({ developers: [] as Developer[] })

export function notify(message: string) {
  workspace.toast = message
  window.setTimeout(() => {
    if (workspace.toast === message) workspace.toast = ''
  }, 4000)
}

export function developerFor(id: string): Developer {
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
