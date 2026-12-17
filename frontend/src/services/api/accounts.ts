import { apiRequest } from './session'
import { json } from './transport'
import type { ApiPayload, AuthResponse } from './types'
import type { ApiReviewList } from './tasks'

export type ApiSkill = { skill_id: string; name: string; category?: string }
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
export type ApiNotification = {
  id: string
  type: string
  title: string
  message?: string
  link?: string
  is_read: boolean
  created_at: string
}

export const accounts = {
  register: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/register', { method: 'POST', body: json(data) }),
  login: (data: ApiPayload) =>
    apiRequest<AuthResponse>('/auth/login', { method: 'POST', body: json(data) }),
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
  listNotifications: async () => {
    const data = await apiRequest<{ items: ApiNotification[]; unread: number }>('/notifications')
    return data.items
  },
  markNotificationRead: (id: string) =>
    apiRequest(`/notifications/${id}/read`, { method: 'POST' }),
  markAllNotificationsRead: () =>
    apiRequest('/notifications/read-all', { method: 'POST' }),
  getCustomerReliability: (userId?: string) =>
    apiRequest<ApiTrustScore>(`/customers/${userId || 'me'}/reliability`),
}
