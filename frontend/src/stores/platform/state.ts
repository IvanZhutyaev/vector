import { computed, reactive, ref } from 'vue'
import type {
  ApiAdminPilot, ApiAdminStats, ApiAdminTask, ApiAdminUser,
  ApiAdminVerificationQueue, ApiDiagnostic, ApiExecutorProfile, ApiMatchMessage,
  ApiMentorPilot, ApiMySkill, ApiNDAAgreement, ApiPaged,
  ApiPilot, ApiPilotEvent, ApiPortfolioProject, ApiReviewList,
  ApiSkill, ApiTrustScore,
} from '../../services/api'
import type { useWorkspaceStore } from '../workspace'

type Workspace = ReturnType<typeof useWorkspaceStore>
export type PlatformContext = { workspace: Workspace; state: ReturnType<typeof createPlatformState> }

type AdminAIUsage = {
  stats: {
    total_calls: number
    total_tokens: number
    total_latency_ms: number
    total_cost_rub?: number
    by_provider: Array<{ provider: string; model?: string; calls: number; tokens: number }>
    by_service?: Array<{ service_type: string; calls: number; tokens: number; cost_rub: number }>
    daily: Array<{ day: string; calls: number; tokens: number }>
  }
  economics?: {
    currency?: string
    diagnostics_completed?: number
    tasks_published?: number
    ai_users?: number
    cost_per_diagnostic?: number
    cost_per_task?: number
    cost_per_user?: number
  }
  logs: Array<{ id: string; service_type?: string; provider?: string; model?: string; calls: number; total_tokens: number; latency_ms: number; estimated_cost?: number; created_at: string }>
}

export function createPlatformState(workspace: Workspace) {
  return {
    error: ref(''),
    proposalWarning: ref(''),
    isLoading: ref(false),
    availableSkills: ref<ApiSkill[]>([]),
    requiredSkills: ref<string[]>([]),
    pilots: reactive<Record<string, ApiPilot | null>>({}),
    pilotAmount: reactive<Record<string, string>>({}),
    pilotNote: reactive<Record<string, string>>({}),
    pilotNda: reactive<Record<string, boolean>>({}),
    pilotNdaRequired: reactive<Record<string, boolean>>({}),
    pilotException: reactive<Record<string, string>>({}),
    pilotEvents: reactive<Record<string, ApiPilotEvent[]>>({}),
    pilotAgreements: reactive<Record<string, ApiNDAAgreement | null>>({}),
    pilotNdaDoc: reactive<Record<string, string>>({}),
    reviewRating: reactive<Record<string, number>>({}),
    reviewText: reactive<Record<string, string>>({}),
    reviewDone: reactive<Record<string, boolean>>({}),
    executorReviews: ref<ApiReviewList | null>(null),
    kpiNotes: reactive<Record<string, Record<string, string>>>({}),
    kpiInputs: reactive<Record<string, Record<string, string>>>({}),
    kpiRows: ref<Array<{ name: string; unit: string; baseline: string | number; target: string | number; direction: string; method: string; description: string }>>([]),
    mySkills: ref<ApiMySkill[]>([]),
    mySkillSelection: reactive<Record<string, boolean>>({}),
    myProjects: ref<ApiPortfolioProject[]>([]),
    mentorPilots: ref<ApiMentorPilot[]>([]),
    projectForm: reactive({ title: '', description: '', technologies: '', industry: '' }),
    legalFormSel: ref(''),
    verificationInn: ref(''),
    verificationPortfolio: ref(''),
    diagnosticsList: ref<ApiDiagnostic[]>([]),
    diagnosticDetail: ref<{ diagnostic: ApiDiagnostic; messages: Array<{ id: string; sender_type: string; content: string; created_at: string }> } | null>(null),
    adminStats: ref<ApiAdminStats | null>(null),
    companyVerification: ref<{ inn: string; verification_status: string; verification_note: string } | null>(null),
    adminUsers: ref<ApiPaged<ApiAdminUser> | null>(null),
    adminTasks: ref<ApiPaged<ApiAdminTask> | null>(null),
    adminPilots: ref<ApiPaged<ApiAdminPilot> | null>(null),
    adminTab: ref<'users' | 'tasks' | 'pilots' | 'ai' | 'verification'>('users'),
    adminAI: ref<AdminAIUsage | null>(null),
    adminVerifications: ref<ApiAdminVerificationQueue | null>(null),
    executorDetail: ref<ApiExecutorProfile | null>(null),
    mentorOptions: ref<ApiExecutorProfile[]>([]),
    matchExplanations: ref<Record<string, { text: string; demo: boolean }>>({}),
    explainingMatch: ref(''),
    customerReliability: ref<ApiTrustScore | null>(null),
    diagResult: ref<Record<string, any> | null>(null),
    diagSource: ref(''),
    draft: reactive({ title: '', category: 'Клиентский сервис', problem: '', process: '', outcome: '', budget: '', timeline: '', isMicrotask: false }),
    chatBusy: ref(false),
    pendingAnswer: ref(''),
    chatPreview: ref(''),
    preparingReport: ref(false),
    publishing: ref(false),
    chatTiming: ref<{ model?: string; latency_ms?: number; demo?: boolean }>(),
    chatMissing: ref<string[]>([]),
    chatLimit: 15,
    matchChatMatchId: ref(''),
    matchMessages: ref<ApiMatchMessage[]>([]),
    matchChatLoading: ref(false),
    matchChatSending: ref(false),

    isDeveloper: computed(() => workspace.profile.role === 'developer'),
    isAdmin: computed(() => workspace.backendRole === 'admin'),
  }
}
