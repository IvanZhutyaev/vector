import { readDialogue, type ChatReply } from '../stream'
import { apiRequest, authenticatedRequest } from './session'
import { LONG_TIMEOUT_MS, json, decodeEnvelope } from './transport'
import type { ApiPayload } from './types'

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

export const diagnostics = {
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
  listDiagnostics: (limit = 50) => apiRequest<ApiDiagnostic[]>(`/diagnostics?limit=${limit}`),
  getDiagnostic: (id: string) =>
    apiRequest<{ diagnostic: ApiDiagnostic; messages: Array<{ id: string; sender_type: string; content: string; created_at: string }> }>(
      `/diagnostics/${id}`,
    ),
}
