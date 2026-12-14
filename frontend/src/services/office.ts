import { unzipSync } from 'fflate'
import Papa from 'papaparse'
import type { DocumentPart } from './documentReader'

export function csvRows(data: ArrayBuffer) {
  const text = new TextDecoder('utf-8', { fatal: true }).decode(data)
  if (text.includes('\0') || text.length > 100000) throw new Error('limit')
  const result = Papa.parse<string[]>(text, { skipEmptyLines: 'greedy', delimitersToGuess: [';', ',', '\t'] })
  if (result.errors.length || result.data.length > 5001 || result.data.some(row => row.length > 64)) throw new Error('csv')
  return result.data
}

export function wordParts(data: ArrayBuffer): DocumentPart[] {
  let count = 0, bytes = 0
  const files = unzipSync(new Uint8Array(data), {
    filter(entry) {
      bytes += entry.originalSize
      if (++count > 300 || bytes > 12 * 1024 ** 2 || /vbaProject\.bin$/i.test(entry.name)) throw new Error('file')
      return entry.name === 'word/document.xml' && entry.originalSize <= 3 * 1024 ** 2
    },
  })
  const body = files['word/document.xml']
  if (!body) throw new Error('file')
  const xml = new TextDecoder('utf-8', { fatal: true }).decode(body)
  if (/<!DOCTYPE|<!ENTITY/i.test(xml)) throw new Error('file')
  const doc = new DOMParser().parseFromString(xml, 'application/xml')
  if (doc.querySelector('parsererror')) throw new Error('file')
  const parts: DocumentPart[] = []
  const paragraphs = doc.getElementsByTagNameNS('*', 'p')
  for (const [i, p] of Array.from(paragraphs).entries()) {
    const text = Array.from(p.getElementsByTagNameNS('*', 't'), t => t.textContent).join('').trim()
    if (text) parts.push({ location: 'Абзац ' + (i + 1), text })
    if (parts.length > 160) throw new Error('limit')
  }
  return parts
}
