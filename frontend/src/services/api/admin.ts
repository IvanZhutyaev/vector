import { apiRequest } from './session'
import { json } from './transport'
import type { ApiPaged } from './types'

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

export const admin = {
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
