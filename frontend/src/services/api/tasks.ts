import { apiRequest } from './session'
import { LONG_TIMEOUT_MS, json } from './transport'
import type { ApiPayload } from './types'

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

export const tasks = {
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
  explainMatch: (matchId: string) =>
    apiRequest<{ explanation: string; source?: string; demo?: boolean }>(`/matches/${matchId}/explain`, { method: 'POST' }, LONG_TIMEOUT_MS),
}
