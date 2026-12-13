import { unzipSync } from 'fflate'
import { readSheet } from 'read-excel-file/universal-single-thread'

self.onmessage = async ({ data }: MessageEvent<ArrayBuffer>) => {
  try {
    let count = 0, bytes = 0
    // Inspect the ZIP directory before expanding worksheets. No files are written to disk.
    unzipSync(new Uint8Array(data), {
      filter(entry) {
        bytes += entry.originalSize
        if (++count > 300 || bytes > 12 * 1024 ** 2 || entry.name.endsWith('vbaProject.bin')) throw new Error()
        return false
      },
    })
    const rows = await readSheet(data, 1)
    if (rows.length > 5001 || rows.some(row => row.length > 64)) throw new Error()
    self.postMessage(rows)
  } catch {
    self.postMessage(null)
  }
}
