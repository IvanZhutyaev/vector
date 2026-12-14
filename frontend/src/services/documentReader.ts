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

async function pdfPages(data: ArrayBuffer, signal: AbortSignal, scanned?: Set<number>) {
  const pdf = await import('pdfjs-dist')
  pdf.GlobalWorkerOptions.workerSrc = (await import('pdfjs-dist/build/pdf.worker.min.mjs?url')).default
  signal.throwIfAborted()
  let ocr: Awaited<ReturnType<typeof import('./scan').scanner>> | undefined
  const task = pdf.getDocument({ data, disableFontFace: true, useSystemFonts: false, useWasm: false, useWorkerFetch: false })
  const cancel = () => { void task.destroy() }
  signal.addEventListener('abort', cancel, { once: true })
  try {
    const doc = await task.promise
    if (doc.numPages > 30) throw new Error('pages')
    const pages: string[] = []
    let hasText = false
    for (let i = 1; i <= doc.numPages; i++) {
      signal.throwIfAborted()
      const page = await doc.getPage(i)
      const content = await page.getTextContent()
      let text = content.items.map(item => 'str' in item ? item.str : '').join(' ').trim()
      if (!text && scanned) {
        if (scanned.size >= 5) throw new Error('scans')
        const { width, height } = page.getViewport({ scale: 1 })
        const scale = Math.min(3, 2200 / Math.max(width, height))
        if (!Number.isFinite(scale) || scale <= 0) throw new Error('file')
        const viewport = page.getViewport({ scale })
        const canvas = document.createElement('canvas')
        canvas.width = Math.ceil(viewport.width)
        canvas.height = Math.ceil(viewport.height)
        await page.render({ canvas, viewport }).promise
        ocr ??= await (await import('./scan')).scanner(signal)
        text = await ocr.read(canvas)
        scanned.add(i)
      }
      page.cleanup()
      if (text.length > 100000) throw new Error('file')
      if (text) hasText = true
      pages.push(text)
    }
    if (!hasText) throw new Error('scan')
    return pages
  } finally {
    ocr?.close()
    signal.removeEventListener('abort', cancel)
    if (!signal.aborted) await task.destroy()
  }
}

export async function inspectDocument(file: File, catalog: Scenario[], signal: AbortSignal) {
  if (!file.size || file.size > 5 * 1024 ** 2) throw new Error('size')
  const data = await file.arrayBuffer()
  signal.throwIfAborted()
  if (/\.pdf$/i.test(file.name)) {
    const pages = await pdfPages(data, signal)
    const results: Finding[] = []
    pages.forEach((text, i) => {
      const found = pageFacts(text, i + 1, catalog)
      if (found) results.push(found)
    })
    return { results: results.sort((a,b) => b.facts.hours! - a.facts.hours!), total: pages.length }
  }
  if (!/\.xlsx$/i.test(file.name)) throw new Error('file')
  const rows = await readWorkbook(data, signal)
  return { results: sheetFacts(rows, catalog), total: Math.max(rows.length - 1, 0) }
}

export type DocumentPart = { location: string; text: string }

export async function readKnowledgeFile(file: File, signal: AbortSignal): Promise<DocumentPart[]> {
  if (!file.size || file.size > 5 * 1024 ** 2) throw new Error('size')
  const data = await file.arrayBuffer()
  signal.throwIfAborted()
  let parts: DocumentPart[]
  if (/\.pdf$/i.test(file.name)) {
    const scanned = new Set<number>()
    const pages = await pdfPages(data, signal, scanned)
    parts = pages.map((text, i) => ({
      location: 'Страница ' + (i + 1) + (scanned.has(i + 1) ? ' · OCR' : ''), text,
    })).filter(p => p.text)
  } else if (/\.docx$/i.test(file.name)) {
    parts = (await import('./office')).wordParts(data)
  } else if (/\.(xlsx|csv)$/i.test(file.name)) {
    const [headers, ...rows] = /\.csv$/i.test(file.name)
      ? (await import('./office')).csvRows(data) : await readWorkbook(data, signal)
    parts = []
    let start = 0, size = 0
    for (const [i, row] of rows.entries()) {
      const text = row.map((value, j) => value == null ? '' :
        (headers?.[j] || 'Столбец ' + (j + 1)) + ' — ' + (value instanceof Date ? value.toISOString() : value)
      ).filter(Boolean).join(' · ')
      if (!text) continue
      size += text.length
      if (size > 100000) throw new Error('limit')
      const last = parts.at(-1)
      if (last && last.text.length + text.length < 780) {
        last.text += '\n' + text
        last.location = 'Строки ' + start + '–' + (i + 2)
      } else {
        start = i + 2
        parts.push({ location: 'Строка ' + start, text })
      }
    }
  } else if (/\.(txt|md)$/i.test(file.name)) {
    const text = new TextDecoder('utf-8', { fatal: true }).decode(data).trim()
    if (text.includes('\0')) throw new Error('file')
    parts = text ? [{ location: 'Текст', text }] : []
  } else throw new Error('file')
  if (!parts.length) throw new Error('empty')
  if (parts.length > 160 || parts.reduce((sum, p) => sum + p.text.length, 0) > 100000) throw new Error('limit')
  return parts
}
