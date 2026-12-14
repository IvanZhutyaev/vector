export interface KnowledgeDocument {
  id: string
  title: string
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
  sources: { document_id: string; title: string; location: string; seq: number; text: string }[]
}

export const example = {
  title: 'Регламент возврата товара',
  text: [
    'Менеджер регистрирует заявку на возврат в CRM.',
    'Склад проверяет состояние товара в течение 48 часов. Если есть повреждения, эксперт оформляет акт.',
    'Бухгалтерия перечисляет деньги в течение 5 рабочих дней после проверки.',
  ].join('\n\n'),
  question: 'Сколько часов склад проверяет состояние товара?',
}
