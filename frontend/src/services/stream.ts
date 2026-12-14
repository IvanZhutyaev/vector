export type ChatReply = {
  id: string
  diagnostic_id: string
  sender_type: string
  content: string
  metadata?: { missing?: string[]; ready?: boolean; demo?: boolean; source?: string; model?: string; latency_ms?: number }
  created_at: string
}

export async function readDialogue(body: ReadableStream<Uint8Array>, preview: (text: string) => void): Promise<ChatReply> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  try {
    while (true) {
      const { value, done } = await reader.read()
      buffer += decoder.decode(value, { stream: !done })
      const lines = buffer.split('\n')
      buffer = done ? '' : lines.pop()!
      for (const line of lines) {
        if (!line.trim()) continue
        const event = JSON.parse(line)
        if (event.type === 'preview' && typeof event.text === 'string') preview(event.text)
        else if (event.type === 'done' && event.data?.id && event.data?.content) return event.data
        else if (event.type === 'error') throw new Error(event.message)
        else throw new Error('Не удалось прочитать ответ помощника.')
      }
      if (done) throw new Error('Ответ прервался. Проверьте историю диалога перед повторной отправкой.')
    }
  } finally {
    await reader.cancel().catch(() => {})
  }
}
