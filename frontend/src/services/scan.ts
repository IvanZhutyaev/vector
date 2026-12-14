import { createWorker, OEM } from 'tesseract.js'

export async function scanner(signal: AbortSignal) {
  signal.throwIfAborted()
  const path = new URL(import.meta.env.BASE_URL + 'ocr/', location.origin).href
  const worker = await createWorker('rus', OEM.LSTM_ONLY, {
    workerPath: path + 'worker.min.js', workerBlobURL: false, corePath: path + 'core.js',
    langPath: path, cacheMethod: 'none', errorHandler: () => { /* recognition rejects the job */ },
  })
  let closed = false
  function close() {
    signal.removeEventListener('abort', close)
    if (!closed) void worker.terminate()
    closed = true
  }
  if (signal.aborted) close()
  signal.throwIfAborted()
  signal.addEventListener('abort', close, { once: true })
  return {
    close,
    async read(canvas: HTMLCanvasElement) {
      signal.throwIfAborted()
      // Terminating the worker alone does not reject a pending recognition job.
      let abort: () => void
      const cancelled = new Promise<never>((_, reject) => {
        abort = () => reject(new Error('timeout'))
        signal.addEventListener('abort', abort, { once: true })
      })
      try {
        const result = await Promise.race([worker.recognize(canvas), cancelled])
        return result.data.text.trim()
      } finally {
        signal.removeEventListener('abort', abort!)
        canvas.width = canvas.height = 0
      }
    },
  }
}
