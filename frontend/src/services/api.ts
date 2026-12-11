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
  created_at: string
  kpi_data: Array<Record<string, unknown>>
}
export type ApiMatch = {
  id: string
  task_id: string
  executor_id: string
  match_score: number
  score_coverage: number
  status: string
  matching_details: {
    explanation?: string[]
    limitations?: string[]
  } | string
  executor: {
    profile_id: string
    headline?: string
    specialization?: string
    experience_years?: number
    hourly_rate?: number
    legal_verification_status?: string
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
  submitted_at?: string | null
  decided_at?: string | null
  deadline_exception_reason?: string
  nda_accepted?: boolean
  simulated_escrow: {
    amount: number
    currency: string
    status: string
    simulated: boolean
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
  verification_status?: string
  confirmed_pilot_count?: number
  trust_score?: number | null
  trust_rating?: ApiTrustScore
}
export type ApiDiagnostic = {
  id: string
  status: string
  ai_source?: string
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
    required_resources?: string[]
  }
}

type ApiEnvelope<T> = {
  success: boolean
  data: T
  error: null | { code?: string; message?: string }
}

const apiBase = () => import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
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

export function saveAuthTokens(tokens: AuthTokens) {
  localStorage.setItem(tokenStorageKey, JSON.stringify(tokens))
}

export function clearAuthTokens() {
  localStorage.removeItem(tokenStorageKey)
}

export function hasAuthTokens() {
  return readAuthTokens() !== null
}

function readAuthTokens(): AuthTokens | null {
  const raw = localStorage.getItem(tokenStorageKey)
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

async function request(path: string, options: RequestInit, token?: string): Promise<Response> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  if (token) headers.set('Authorization', `Bearer ${token}`)
  return fetch(`${apiBase()}/api/v1${path}`, { ...options, headers })
}

async function refreshTokens(tokens: AuthTokens): Promise<AuthTokens> {
  const response = await request('/auth/refresh', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: tokens.refresh_token }),
  })
  const refreshed = await decodeEnvelope<AuthTokens>(response)
  saveAuthTokens(refreshed)
  return refreshed
}

export async function apiRequest<T = unknown>(path: string, options: RequestInit = {}): Promise<T> {
  let tokens = readAuthTokens()
  let response = await request(path, options, tokens?.access_token)
  if (response.status === 401 && tokens && path !== '/auth/refresh') {
    try {
      tokens = await refreshTokens(tokens)
      response = await request(path, options, tokens.access_token)
    } catch (error) {
      clearAuthTokens()
      throw error
    }
  }
  return decodeEnvelope<T>(response)
}

const json = (value: unknown) => JSON.stringify(value)

export const platformApi = {
  register: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/register', { method: 'POST', body: json(data) }),
  login: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/login', { method: 'POST', body: json(data) }),
  createCompany: (data: ApiPayload) =>
    apiRequest<ApiPayload>('/companies', { method: 'POST', body: json(data) }),
  getCompany: (id: string) => apiRequest<ApiPayload>(`/companies/${id}`),
  updateCompany: (id: string, data: ApiPayload) =>
    apiRequest<ApiPayload>(`/companies/${id}`, { method: 'PATCH', body: json(data) }),
  createExecutorProfile: (data: ApiPayload) =>
    apiRequest<ApiPayload>('/executors/profile', { method: 'POST', body: json(data) }),
  getExecutorProfile: (id: string) => apiRequest<ApiExecutorProfile>(`/executors/${id}`),
  updateExecutorProfile: (id: string, data: ApiPayload) =>
    apiRequest<ApiPayload>(`/executors/profile/${id}`, { method: 'PATCH', body: json(data) }),
  listSkills: () => apiRequest<ApiSkill[]>('/skills'),
  replaceMySkills: (skills: Array<{ skill_id: string; proficiency_level: number }>) =>
    apiRequest<ApiSkill[]>('/executors/me/skills', { method: 'PUT', body: json({ skills }) }),
  createDiagnostic: (data: ApiPayload) =>
    apiRequest<ApiDiagnostic>('/diagnostics', { method: 'POST', body: json(data) }),
  sendDiagnosticMessage: (id: string, content: string) =>
    apiRequest<{ content: string; sender_type: string }>(`/diagnostics/${id}/messages`, {
      method: 'POST',
      body: json({ content }),
    }),
  completeDiagnostic: (id: string) =>
    apiRequest<ApiDiagnostic>(`/diagnostics/${id}/complete`, { method: 'POST' }),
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
  publishTask: (id: string) =>
    apiRequest<ApiTask>(`/tasks/${id}/publish`, { method: 'POST' }),
  getTask: (id: string) => apiRequest<ApiTask>(`/tasks/${id}`),
  matchTask: (taskId: string) =>
    apiRequest<{ matches: ApiMatch[] }>(`/tasks/${taskId}/match`, { method: 'POST' }),
  getMatches: (taskId: string) => apiRequest<ApiMatch[]>(`/tasks/${taskId}/matches`),
  startPilot: (taskId: string, agreedAmount: number) =>
    apiRequest(`/tasks/${taskId}/pilot`, {
      method: 'POST',
      body: json({ agreed_amount: agreedAmount }),
    }),
  getTaskPilot: (taskId: string) => apiRequest<ApiPilot>(`/tasks/${taskId}/pilot`),
  submitPilot: (pilotId: string, results: Array<Record<string, unknown>>) =>
    apiRequest(`/pilots/${pilotId}/submit`, { method: 'POST', body: json({ results }) }),
  decidePilot: (pilotId: string, decision: ApiPayload) =>
    apiRequest(`/pilots/${pilotId}/decision`, { method: 'POST', body: json(decision) }),
  assignExecutor: (taskId: string, matchId: string) =>
    apiRequest<ApiTask>(`/tasks/${taskId}/assign`, {
      method: 'POST',
      body: json({ match_id: matchId }),
    }),
  listMyMatches: () =>
    apiRequest<Array<{ match: ApiMatch; task: { id: string; title: string; industry: string } }>>(
      '/executors/me/matches',
    ),
  respondToMatch: (matchId: string, decision: 'accept' | 'decline') =>
    apiRequest(`/executors/me/matches/${matchId}/respond`, {
      method: 'POST',
      body: json({ decision }),
    }),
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
