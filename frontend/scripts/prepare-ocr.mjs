import { copyFile, mkdir } from 'node:fs/promises'

// The browser loads these assets on demand. No runtime requests to a CDN.
const assets = {
  'worker.min.js': 'tesseract.js/dist/worker.min.js',
  'core.js': 'tesseract.js-core/tesseract-core-lstm.wasm.js',
  'rus.traineddata.gz': '@tesseract.js-data/rus/4.0.0_best_int/rus.traineddata.gz',
}
await mkdir('public/ocr', { recursive: true })
for (const [file, source] of Object.entries(assets)) {
  await copyFile('node_modules/' + source, 'public/ocr/' + file)
}
