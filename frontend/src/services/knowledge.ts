export interface KnowledgeDocument {
  id: string
  title: string
  version: number
  indexed_at: string
  count: number
  created_at: string
  encoder: string
}
export type Claim = { text: string; source: number }
export interface Reading {
  model?: string
  latency_ms?: number

  provider: 'local' | 'gigachat' | 'none' | 'extract' | 'fallback'
  search: 'hybrid' | 'lexical' | 'overview'
  claims: Claim[]
  steps: Claim[]
  total: number
  conflict?: boolean
  sources: { version: number; document_id: string; title: string; location: string; seq: number; text: string }[]
}

export { returns as example } from './sever.ts'
