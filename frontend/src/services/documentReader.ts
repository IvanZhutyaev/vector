import type { Scenario } from './demo'
import { pageFacts, sheetFacts, type Finding } from './documentFacts'

async function readWorkbook(data: ArrayBuffer, signal: AbortSignal) {
  const worker = new Worker(new URL('./sheet.worker.ts', import.meta.url), { type: 'module' })
  try {
    return await new Promise<unknown[][]>((resolve, reject) => {
      signal.addEventListener('abort', () => reject(new Error('abort')), { once: true })
      worker.onerror = () => reject(new Error('file'))
      worker.onmessage = e => Array.isArray(e.data) ? resolve(e.data) : reject(new Error('file'))
      worker.postMessage(data, [data])
    })
  } finally {
    worker.terminate()
  }
}

async function readPdf(data: ArrayBuffer, catalog: Scenario[], signal: AbortSignal) {
  const pdf = await import('pdfjs-dist')
  pdf.GlobalWorkerOptions.workerSrc = (await import('pdfjs-dist/build/pdf.worker.min.mjs?url')).default
  signal.throwIfAborted()
  const task = pdf.getDocument({ data, disableFontFace: true, useSystemFonts: false, useWasm: false, useWorkerFetch: false })
  const cancel = () => { void task.destroy() }
  signal.addEventListener('abort', cancel, { once: true })
  try {
    const doc = await task.promise
    if (doc.numPages > 30) throw new Error('pages')
    const results: Finding[] = []
    let hasText = false
    for (let i = 1; i <= doc.numPages; i++) {
      signal.throwIfAborted()
      const page = await doc.getPage(i)
      const content = await page.getTextContent()
      const text = content.items.map(item => 'str' in item ? item.str : '').join(' ').trim()
      page.cleanup()
      if (text.length > 100000) throw new Error('file')
      if (text) hasText = true
      const found = pageFacts(text, i, catalog)
      if (found) results.push(found)
    }
    if (!hasText) throw new Error('scan')
    return { results: results.sort((a,b) => b.facts.hours! - a.facts.hours!), total: doc.numPages }
  } finally {
    signal.removeEventListener('abort', cancel)
    if (!signal.aborted) await task.destroy()
  }
}

export async function inspectDocument(file: File, catalog: Scenario[], signal: AbortSignal) {
  if (!file.size || file.size > 5 * 1024 ** 2) throw new Error('size')
  const data = await file.arrayBuffer()
  signal.throwIfAborted()
  if (/\.pdf$/i.test(file.name)) return readPdf(data, catalog, signal)
  if (!/\.xlsx$/i.test(file.name)) throw new Error('file')
  const rows = await readWorkbook(data, signal)
  return { results: sheetFacts(rows, catalog), total: Math.max(rows.length - 1, 0) }
}
