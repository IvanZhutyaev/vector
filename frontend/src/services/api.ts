import { readDialogue, type ChatReply } from './stream'

export type HealthStatus = {
  status: string
  service: string
}

export type DependencyHealth = {
  status: string
  ai?: HealthStatus
  error?: string
}

export type ApiPayload = Record<string, unknown>
export type AuthTokens = { access_token: string; refresh_token: string }
export type AuthResponse = {
  user: { id: string; email: string; role: string }
  tokens: AuthTokens
}
export type ApiSkill = { skill_id: string; name: string; category?: string }
export type ApiTask = {
  updated_at: string
  id: string
  customer_id: string
  company_id: string
  title: string
  description: string
  category: string
  industry: string
  required_skills: string[]
  technologies: string[]
  budget_min?: number
  budget_max?: number
  currency: string
  deadline?: string
  complexity?: string
  status: string
  is_microtask?: boolean
  created_at: string
  kpi_data: Array<Record<string, unknown>>
}
export type ApiMatchMessage = {
  id: string
  match_id: string
  sender_id: string
  sender_name?: string
  sender_role?: 'customer' | 'executor' | string
  content: string
  created_at: string
}
export type ApiMatchDetails = {
  criteria?: Record<string, { score: number | null; evidence: string[] | null; status: string }>
  verified_required_skills?: number
  missing_skills?: string[]
  explanation?: string[]
  limitations?: string[]
  task_fit?: number | null
  task_fit_coverage?: number
  reliability?: number | null
  reliability_status?: string
  repeat_collaboration?: boolean
}
export type ApiOffer = {
  revision: number
  amount: number
  scope: string
  deadline: string
  milestones: Array<{ title: string; due: string }>
}
export type ApiMatch = {
  offer?: ApiOffer
  id: string
  task_id: string
  executor_id: string
  match_score: number
  score_coverage: number
  status: string
  matching_details: ApiMatchDetails | string
  executor: {
    profile_id: string
    headline?: string
    specialization?: string
    experience_years?: number
    hourly_rate?: number
    legal_verification_status?: string
    level?: string
    mentor_name?: string
    trust_score?: number
  }
}
export type ApiKPI = {
  name: string
  description?: string
  unit?: string
  baseline?: number | null
  target?: number | null
  direction?: string
  measurement_method?: string
}
export type ApiKPIResult = {
  name: string
  actual_value: number | null
  notes?: string
}
export type ApiPilot = {
  id: string
  task_id: string
  executor_id: string
  status: string
  kpi_snapshot: ApiKPI[]
  results?: ApiKPIResult[]
  customer_note?: string
  agreed_amount: number
  currency: string
  created_at: string
  updated_at?: string
  submitted_at?: string | null
  decided_at?: string | null
  deadline_exception_reason?: string
  nda_required?: boolean
  nda_accepted?: boolean
  is_microtask?: boolean
  mentor_id?: string | null
  mentor_name?: string
  simulated_escrow: {
    amount: number
    currency: string
    status: string
    simulated: boolean
    commission_amount?: number | null
    payout_amount?: number | null
  }
}
export type ApiTrustScore = {
  score: number | null
  status: string
  data_coverage: number
  available_criteria_count: number
  confirmed_pilot_count: number
  criteria: Array<{
    name: string
    weight: number
    score: number | null
    sample_size: number
    status: string
  }>
}
export type ApiExecutorProfile = {
  id: string
  user_id: string
  headline?: string
  description?: string
  experience_years?: number
  specialization?: string
  hourly_rate?: number
  availability?: string
  legal_form?: string
  legal_verification_status?: string
  level?: string
  mentor_id?: string
  mentor_name?: string
  verification_status?: string
  confirmed_pilot_count?: number
  inn?: string
  portfolio_url?: string
  trust_score?: number | null
  trust_rating?: ApiTrustScore
  created_at?: string
  skills?: Array<{ skill_id: string; name: string; category?: string; proficiency_level?: number; verified?: boolean }>
  projects?: Array<{ id: string; title: string; description?: string; technologies?: string[]; industry?: string; project_status?: string; verification_status?: string }>
}
export type ApiPilotEvent = {
  id: string
  pilot_id: string
  actor_id?: string | null
  event_type: string
  details: Record<string, unknown>
  created_at: string
}
export type ApiNDAAgreement = {
  id: string
  pilot_id: string
  customer_id: string
  executor_id: string
  status: string
  accepted_by_customer_at?: string | null
  accepted_by_executor_at?: string | null
  document_reference?: string
  created_at: string
  updated_at: string
}
export type ApiMentorPilot = ApiPilot & {
  task_title: string
  junior_name: string
  junior_headline?: string
  customer_company?: string
}
export type ApiReview = {
  id: string
  pilot_id: string
  task_id: string
  author_id: string
  author_role: 'customer' | 'executor'
  subject_type: 'executor' | 'customer'
  subject_id: string
  rating: number
  text: string
  created_at: string
  author: { id: string; name: string; role: string }
}
export type ApiReviewList = {
  summary: { count: number; avg_rating: number | null }
  items: ApiReview[]
}
export type ApiPortfolioProject = {
  id: string
  executor_id: string
  title: string
  description?: string
  technologies: string[]
  industry?: string
  project_status: string
  verification_status: string
  created_at: string
}
export type ApiMySkill = {
  skill_id: string
  name: string
  category?: string
  proficiency_level: number
  verified: boolean
}
export type ApiUser = {
  id: string
  email: string
  first_name?: string
  last_name?: string
  role: string
  status: string
}
export type ApiAdminStats = {
  users_total: number
  customers: number
  executors: number
  admins: number
  tasks_total: number
  tasks_published: number
  pilots_total: number
  pilots_accepted: number
  matches_total: number
  trust_events_total: number
  diagnostics_total: number
  diagnostics_completed: number
  commission_revenue: number
  commission_currency: string
}
export type ApiAdminUser = {
  id: string
  email: string
  first_name?: string
  last_name?: string
  role: string
  status: string
  created_at: string
}
export type ApiAdminVerificationExecutor = {
  user_id: string
  email: string
  name?: string
  legal_form?: string
  verification_status: string
  legal_verification_status: string
  inn?: string
  portfolio_url?: string
  submitted_at: string
}
export type ApiAdminVerificationCompany = {
  id: string
  name: string
  owner_email: string
  inn?: string
  created_at: string
}
export type ApiAdminVerificationQueue = {
  executors: ApiAdminVerificationExecutor[]
  companies: ApiAdminVerificationCompany[]
}
export type ApiAdminTask = {
  id: string
  title: string
  status: string
  category?: string
  industry?: string
  customer_email: string
  budget_min?: number | null
  budget_max?: number | null
  currency: string
  created_at: string
}
export type ApiAdminPilot = {
  id: string
  task_id: string
  task_title: string
  status: string
  agreed_amount: number
  currency: string
  customer_email: string
  executor_email: string
  nda_accepted: boolean
  nda_required: boolean
  created_at: string
}
export type ApiPaged<T> = { items: T[]; total: number; limit: number; offset: number }
export type ApiDiagnostic = {
  company_id?: string
  id: string
  status: string
  ai_source?: string
  created_at?: string
  updated_at?: string
  result_data?: Record<string, any>
  task_draft?: {
    title: string
    problem_description: string
    goal: string
    functional_requirements?: string[]
    expected_result?: string
    technology_approach?: string[]
    acceptance_criteria?: string[]
    kpis?: Array<Record<string, unknown>>
    limitations?: string[]
    estimated_timeline?: string
    estimated_budget?: string
    estimate_rationale?: string
    required_resources?: string[]
  }
}

type ApiEnvelope<T> = {
  success: boolean
  data: T
  error: null | { code?: string; message?: string }
}

const DEFAULT_TIMEOUT_MS = 30_000
// AI-эндпоинты (диагностика, matching, explain) могут идти до ~90с на бэке.
const LONG_TIMEOUT_MS = 120_000
const RETRY_DELAY_MS = 800
const RETRYABLE_STATUSES = new Set([502, 503, 504])

// Пустой VITE_API_BASE_URL = same-origin запросы через vite-прокси /api.
// Это работает с любого устройства в LAN и не требует CORS.
// Для статического прод-развёртывания без прокси задайте абсолютный URL.
const apiBase = () => {
  const value = import.meta.env.VITE_API_BASE_URL
  return value === undefined || value === '' ? '' : value.replace(/\/+$/, '')
}
const tokenStorageKey = 'vector-auth-tokens'

export class ApiError extends Error {
  readonly status: number
  readonly code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

// Токены и состояние workspace хранятся в sessionStorage, а не localStorage:
// sessionStorage изолирован по вкладкам, поэтому вход в другой аккаунт в одной
// вкладке не разлогинивает остальные. Компромисс: закрытие вкладки = выход.
export function saveAuthTokens(tokens: AuthTokens) {
  sessionStorage.setItem(tokenStorageKey, JSON.stringify(tokens))
}

export function clearAuthTokens() {
  sessionStorage.removeItem(tokenStorageKey)
}

export function hasAuthTokens() {
  return readAuthTokens() !== null
}

function readAuthTokens(): AuthTokens | null {
  const raw = sessionStorage.getItem(tokenStorageKey)
  if (!raw) return null
  try {
    const value: unknown = JSON.parse(raw)
    if (
      typeof value === 'object' &&
      value !== null &&
      'access_token' in value &&
      'refresh_token' in value &&
      typeof value.access_token === 'string' &&
      typeof value.refresh_token === 'string'
    ) {
      return { access_token: value.access_token, refresh_token: value.refresh_token }
    }
  } catch {
    clearAuthTokens()
  }
  return null
}

async function decodeEnvelope<T>(response: Response): Promise<T> {
  const body: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    const envelope = body as Partial<ApiEnvelope<unknown>> | null
    throw new ApiError(
      envelope?.error?.message || `API request failed: ${response.status}`,
      response.status,
      envelope?.error?.code,
    )
  }
  if (
    typeof body !== 'object' ||
    body === null ||
    !('success' in body) ||
    body.success !== true ||
    !('data' in body)
  ) {
    throw new ApiError('Backend returned an unexpected response', response.status)
  }
  return body.data as T
}

async function request(path: string, options: RequestInit, token?: string, timeoutMs = DEFAULT_TIMEOUT_MS): Promise<Response> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  if (token) headers.set('Authorization', `Bearer ${token}`)
  try {
    return await fetch(`${apiBase()}/api/v1${path}`, {
      ...options,
      headers,
      signal: options.signal ? AbortSignal.any([options.signal, AbortSignal.timeout(timeoutMs)]) : AbortSignal.timeout(timeoutMs),
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'TimeoutError') {
      throw new ApiError('Сервер не ответил вовремя. Попробуйте ещё раз.', 0, 'TIMEOUT')
    }
    if (error instanceof TypeError) {
      throw new ApiError('Не удалось связаться с сервером. Проверьте, что backend запущен.', 0, 'NETWORK')
    }
    throw error
  }
}

let refreshInFlight: Promise<AuthTokens> | null = null

function refreshTokens(tokens: AuthTokens): Promise<AuthTokens> {
  // Single-flight: параллельные 401 не должны плодить конкурентные refresh.
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const response = await request('/auth/refresh', {
        method: 'POST',
        body: JSON.stringify({ refresh_token: tokens.refresh_token }),
      })
      const refreshed = await decodeEnvelope<AuthTokens>(response)
      if (readAuthTokens()?.refresh_token === tokens.refresh_token) saveAuthTokens(refreshed)
      return refreshed
    })().finally(() => {
      refreshInFlight = null
    })
  }
  return refreshInFlight
}

function isRetryable(error: unknown, method?: string): boolean {
  if (method && method !== 'GET') return false
  if (!(error instanceof ApiError)) return false
  return error.code === 'NETWORK' || error.code === 'TIMEOUT' || RETRYABLE_STATUSES.has(error.status)
}

async function authenticatedRequest(path: string, options: RequestInit, timeoutMs: number) {
  let tokens = readAuthTokens()
  let response = await request(path, options, tokens?.access_token, timeoutMs)
  if (response.status === 401 && tokens && path !== '/auth/refresh') {
    try {
      tokens = await refreshTokens(tokens)
    } catch (refreshError) {
      clearAuthTokens()
      throw refreshError
    }
    // A cancelled or timed-out retry does not invalidate the refreshed session.
    response = await request(path, options, tokens.access_token, timeoutMs)
  }
  return response
}

export async function apiRequest<T = unknown>(
  path: string,
  options: RequestInit = {},
  timeoutMs = DEFAULT_TIMEOUT_MS,
): Promise<T> {
  const attempt = async (): Promise<T> => {
    const response = await authenticatedRequest(path, options, timeoutMs)
    return decodeEnvelope<T>(response)
  }
  try {
    return await attempt()
  } catch (error) {
    const method = (options.method || 'GET').toUpperCase()
    if (!isRetryable(error, method)) throw error
    await new Promise(resolve => setTimeout(resolve, RETRY_DELAY_MS))
    return attempt()
  }
}

const json = (value: unknown) => JSON.stringify(value)

export const platformApi = {
  register: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/register', { method: 'POST', body: json(data) }),
  login: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/login', { method: 'POST', body: json(data) }),
  logout: async () => {
    if (refreshInFlight) await refreshInFlight.catch(() => null)
    const tokens = readAuthTokens()
    try {
      await apiRequest('/auth/logout', {
        method: 'POST',
        body: json({ refresh_token: tokens?.refresh_token || '' }),
      })
    } finally {
      clearAuthTokens()
    }
  },
  createCompany: (data: ApiPayload) =>
    apiRequest<ApiPayload>('/companies', { method: 'POST', body: json(data) }),
  getCompany: (id: string) => apiRequest<ApiPayload>(`/companies/${id}`),
  getMyCompany: () => apiRequest<ApiPayload>('/companies/me'),
  updateCompany: (id: string, data: ApiPayload) =>
    apiRequest<ApiPayload>(`/companies/${id}`, { method: 'PATCH', body: json(data) }),
  createExecutorProfile: (data: ApiPayload) =>
    apiRequest<ApiPayload>('/executors/profile', { method: 'POST', body: json(data) }),
  getExecutorProfile: (id: string) => apiRequest<ApiExecutorProfile>(`/executors/${id}`),
  listExecutors: () => apiRequest<ApiExecutorProfile[]>('/executors'),
  updateExecutorProfile: (id: string, data: ApiPayload) =>
    apiRequest<ApiPayload>(`/executors/profile/${id}`, { method: 'PATCH', body: json(data) }),
  listSkills: () => apiRequest<ApiSkill[]>('/skills'),
  replaceMySkills: (skills: Array<{ skill_id: string; proficiency_level: number }>) =>
    apiRequest<ApiSkill[]>('/executors/me/skills', { method: 'PUT', body: json({ skills }) }),
  createDiagnostic: (data: ApiPayload) =>
    apiRequest<ApiDiagnostic>('/diagnostics', { method: 'POST', body: json(data) }),
  sendDiagnosticMessage: async (id: string, content: string, preview: (text: string) => void) => {
    const response = await authenticatedRequest(`/diagnostics/${id}/messages`, {
      method: 'POST',
      headers: { Accept: 'application/x-ndjson' },
      body: json({ content }),
    }, LONG_TIMEOUT_MS)
    if (!response.ok || !response.headers.get('Content-Type')?.includes('application/x-ndjson')) {
      return decodeEnvelope<ChatReply>(response)
    }
    if (!response.body) throw new Error('Сервер не вернул ответ.')
    return readDialogue(response.body, preview)
  },
  completeDiagnostic: (id: string) =>
    apiRequest<ApiDiagnostic>(`/diagnostics/${id}/complete`, { method: 'POST' }, LONG_TIMEOUT_MS),
  updateTaskDraft: (id: string, draft: ApiPayload) =>
    apiRequest<ApiDiagnostic>(`/diagnostics/${id}/task-draft`, { method: 'PATCH', body: json(draft) }),
  diagnosticResult: (id: string) =>
    apiRequest<{ result: ApiPayload; task_draft: ApiDiagnostic['task_draft']; ai_source: string }>(
      `/diagnostics/${id}/result`,
    ),
  createTask: (data: ApiPayload) =>
    apiRequest<ApiTask>('/tasks', { method: 'POST', body: json(data) }),
  listTasks: () =>
    apiRequest<{ items: ApiTask[]; pagination: { total: number } }>('/tasks'),
  launchDraft: (id: string, terms: ApiPayload) =>
    apiRequest<ApiTask>(`/tasks/${id}/launch`, { method: 'POST', body: json(terms) }),
  publishTask: (id: string) =>
    apiRequest<ApiTask>(`/tasks/${id}/publish`, { method: 'POST' }),
  getTask: (id: string) => apiRequest<ApiTask>(`/tasks/${id}`),
  matchTask: (taskId: string) =>
    apiRequest<{ matches: ApiMatch[] }>(`/tasks/${taskId}/match`, { method: 'POST' }, LONG_TIMEOUT_MS),
  getMatches: (taskId: string) => apiRequest<ApiMatch[]>(`/tasks/${taskId}/matches`),
  startPilot: (taskId: string, agreedAmount: number) =>
    apiRequest<ApiPilot>(`/tasks/${taskId}/pilot`, {
      method: 'POST',
      body: json({ agreed_amount: agreedAmount }),
    }),
  getTaskPilot: (taskId: string) => apiRequest<ApiPilot>(`/tasks/${taskId}/pilot`),
  listMentorPilots: () => apiRequest<ApiMentorPilot[]>(`/mentors/me/pilots`),
  submitPilot: (pilotId: string, results: Array<Record<string, unknown>>) =>
    apiRequest(`/pilots/${pilotId}/submit`, { method: 'POST', body: json({ results }) }),
  decidePilot: (pilotId: string, decision: ApiPayload) =>
    apiRequest(`/pilots/${pilotId}/decision`, { method: 'POST', body: json(decision) }),
  saveOffer: (id: string, offer: ApiOffer) =>
    apiRequest<ApiOffer>(`/matches/${id}/offer`, { method: 'PUT', body: json(offer) }),
  reportMilestone: (id: string, position: number, note: string) =>
    apiRequest(`/pilots/${id}/milestones`, { method: 'POST', body: json({ position, note }) }),
  assignExecutor: (taskId: string, matchId: string, revision: number) =>
    apiRequest<ApiTask>(`/tasks/${taskId}/assign`, {
      method: 'POST',
      body: json({ match_id: matchId, offer_revision: revision }),
    }),
  startPilotRequest: (taskId: string, agreedAmount: number, ndaRequired: boolean) =>
    apiRequest<ApiPilot>(`/tasks/${taskId}/pilot`, {
      method: 'POST',
      body: json({ agreed_amount: agreedAmount, nda_required: ndaRequired }),
    }),
  getPilotEvents: (pilotId: string) => apiRequest<ApiPilotEvent[]>(`/pilots/${pilotId}/events`),
  getPilotNDA: (pilotId: string) => apiRequest<ApiNDAAgreement | null>(`/pilots/${pilotId}/nda`),
  acceptPilotNDA: (pilotId: string, documentReference?: string) =>
    apiRequest<ApiNDAAgreement>(`/pilots/${pilotId}/nda/accept`, {
      method: 'POST',
      body: json({ document_reference: documentReference || '' }),
    }),
  createPilotReview: (pilotId: string, rating: number, text: string) =>
    apiRequest<ApiReview>(`/pilots/${pilotId}/review`, {
      method: 'POST',
      body: json({ rating, text }),
    }),
  listExecutorReviews: (profileId: string) =>
    apiRequest<ApiReviewList>(`/executors/${profileId}/reviews`),
  listMyReviews: () => apiRequest<ApiReviewList>('/reviews/mine'),
  getExecutorVerification: (profileId: string) =>
    apiRequest<{ executor_id: string; verification_status: string; legal_form?: string; legal_verification_status: string }>(
      `/executors/${profileId}/verification`,
    ),
  submitExecutorVerification: (legalForm?: string, inn?: string, portfolioUrl?: string) =>
    apiRequest<ApiExecutorProfile>('/executors/me/verification', {
      method: 'POST',
      body: json({ legal_form: legalForm || '', inn: inn || '', portfolio_url: portfolioUrl || '' }),
    }),
  getExecutorTrustScore: (profileId: string) => apiRequest<ApiTrustScore>(`/executors/${profileId}/trust-score`),
  getExecutorTrustDetails: (profileId: string) =>
    apiRequest<{ confirmed_pilot_count: number; events_truncated: boolean; trust_score: ApiTrustScore }>(
      `/executors/${profileId}/trust-score/details`,
    ),
  getExecutorTrustHistory: (profileId: string) =>
    apiRequest<Array<{ id: string; pilot_id: string; task_id: string; event_type: string; created_at: string }>>(
      `/executors/${profileId}/trust-score/history`,
    ),
  getMyExecutorProfile: () => apiRequest<ApiExecutorProfile>('/executors/me'),
  getMySkills: () => apiRequest<ApiMySkill[]>('/executors/me/skills'),
  listMyProjects: () => apiRequest<ApiPortfolioProject[]>('/executors/me/projects'),
  createProject: (data: ApiPayload) =>
    apiRequest<ApiPortfolioProject>('/executors/me/projects', { method: 'POST', body: json(data) }),
  getMe: () => apiRequest<ApiUser>('/users/me'),
  updateMe: (data: { first_name?: string; last_name?: string }) =>
    apiRequest<ApiUser>('/users/me', { method: 'PATCH', body: json(data) }),
  listDiagnostics: (limit = 50) => apiRequest<ApiDiagnostic[]>(`/diagnostics?limit=${limit}`),
  getDiagnostic: (id: string) =>
    apiRequest<{ diagnostic: ApiDiagnostic; messages: Array<{ id: string; sender_type: string; content: string; created_at: string }> }>(
      `/diagnostics/${id}`,
    ),
  adminStats: () => apiRequest<ApiAdminStats>('/admin/stats'),
  adminUsers: (params: { role?: string; status?: string; limit?: number; offset?: number } = {}) => {
    const query = new URLSearchParams()
    if (params.role) query.set('role', params.role)
    if (params.status) query.set('status', params.status)
    query.set('limit', String(params.limit ?? 50))
    query.set('offset', String(params.offset ?? 0))
    return apiRequest<ApiPaged<ApiAdminUser>>(`/admin/users?${query}`)
  },
  adminTasks: (limit = 50, offset = 0) =>
    apiRequest<ApiPaged<ApiAdminTask>>(`/admin/tasks?limit=${limit}&offset=${offset}`),
  adminPilots: (limit = 50, offset = 0) =>
    apiRequest<ApiPaged<ApiAdminPilot>>(`/admin/pilots?limit=${limit}&offset=${offset}`),
  moderateUser: (userId: string, action: 'block' | 'unblock' | 'verify' | 'reject') =>
    apiRequest<{ moderated: boolean }>(`/admin/users/${userId}/moderate`, {
      method: 'POST',
      body: json({ action }),
    }),
  adminVerifications: () => apiRequest<ApiAdminVerificationQueue>('/admin/verifications'),
  moderateCompanyVerification: (companyId: string, action: 'verify' | 'reject', note?: string) =>
    apiRequest<{ moderated: boolean }>(`/admin/companies/${companyId}/verification`, {
      method: 'POST',
      body: json({ action, note: note || '' }),
    }),
  applyToTask: (taskId: string) =>
    apiRequest<ApiMatch>(`/tasks/${taskId}/apply`, { method: 'POST' }),
  listMyMatches: () =>
    apiRequest<Array<{ match: ApiMatch; task: { id: string; title: string; industry: string } }>>(
      '/executors/me/matches',
    ),
  respondToMatch: (matchId: string, decision: 'accept' | 'decline') =>
    apiRequest(`/executors/me/matches/${matchId}/respond`, {
      method: 'POST',
      body: json({ decision }),
    }),
  listMatchMessages: (matchId: string) =>
    apiRequest<ApiMatchMessage[]>(`/matches/${matchId}/messages`),
  sendMatchMessage: (matchId: string, content: string) =>
    apiRequest<ApiMatchMessage>(`/matches/${matchId}/messages`, {
      method: 'POST',
      body: json({ content }),
    }),
  listNotifications: async () => {
    const data = await apiRequest<{ items: ApiNotification[]; unread: number }>('/notifications')
    return data.items
  },
  markNotificationRead: (id: string) =>
    apiRequest(`/notifications/${id}/read`, { method: 'POST' }),
  markAllNotificationsRead: () =>
    apiRequest('/notifications/read-all', { method: 'POST' }),
  explainMatch: (matchId: string) =>
    apiRequest<{ explanation: string; source?: string; demo?: boolean }>(`/matches/${matchId}/explain`, { method: 'POST' }, LONG_TIMEOUT_MS),
  getCustomerReliability: (userId?: string) =>
    apiRequest<ApiTrustScore>(`/customers/${userId || 'me'}/reliability`),
  adminAIUsage: (days = 30, limit = 50) =>
    apiRequest<{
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
        period_days?: number
        diagnostics_completed?: number
        tasks_published?: number
        ai_users?: number
        cost_per_diagnostic?: number
        cost_per_task?: number
        cost_per_user?: number
      }
      logs: Array<{ id: string; user_id?: string; service_type?: string; provider?: string; model?: string; calls: number; total_tokens: number; latency_ms: number; estimated_cost?: number; created_at: string }>
    }>(`/admin/ai-usage?days=${days}&limit=${limit}`),
}

export type ApiNotification = {
  id: string
  type: string
  title: string
  message?: string
  link?: string
  is_read: boolean
  created_at: string
}

async function getJson<T>(path: string): Promise<T> {
  const response = await fetch(`${apiBase()}${path}`)
  const body = (await response.json()) as T
  if (!response.ok) throw new Error(`request failed: ${response.status}`)
  return body
}

export function getBackendHealth() {
  return getJson<HealthStatus>('/health')
}

export function getDependencyHealth() {
  return getJson<DependencyHealth>('/health/dependencies')
}

// Keep provisioning independent of the current tab's credentials until it succeeds.
export async function provisionDemo<T>(path: string, token: string, data: unknown): Promise<T> {
  const response = await request(path, { method: 'POST', body: json(data) }, token, 120000)
  return decodeEnvelope<T>(response)
}
