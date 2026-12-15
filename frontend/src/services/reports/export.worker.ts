import type { Report } from './model.ts'

const writers = {
  pdf: () => import('./pdf.ts'),
  docx: () => import('./word.ts'),
  xlsx: () => import('./excel.ts'),
}
export type Format = keyof typeof writers

self.onmessage = async ({ data }:MessageEvent<{ format:Format; report:Report }>) => {
  try {
    const writer = await writers[data.format]()
    self.postMessage(await writer.render(data.report))
  } catch {
    self.postMessage(null)
  }
}
