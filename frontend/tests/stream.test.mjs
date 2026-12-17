import assert from 'node:assert/strict'
import test from 'node:test'
import { readDialogue } from '../src/services/stream.ts'

function splitBytes(text) {
  return new ReadableStream({
    start(controller) {
      for (const byte of new TextEncoder().encode(text)) controller.enqueue(Uint8Array.of(byte))
      controller.close()
    },
  })
}

test('stream preserves UTF-8 across chunks and uses the committed response', async () => {
  const parts = []
  const data = await readDialogue(splitBytes('{"type":"preview","text":"Сколько"}\n{"type":"done","data":{"id":"a","content":"Сколько минут?"}}'), text => parts.push(text))
  assert.deepEqual(parts, ['Сколько'])
  assert.equal(data.content, 'Сколько минут?')
})

test('interruption never promotes a preview to a saved message', async () => {
  await assert.rejects(readDialogue(splitBytes('{"type":"preview","text":"Когда"}\n'), () => {}), /прервался/)
  await assert.rejects(readDialogue(splitBytes('{"type":"error","message":"Ошибка записи"}\n'), () => {}), /Ошибка записи/)
})

test('unknown events or incomplete final records cannot be displayed as replies', async () => {
  for (const event of [
    { type: 'update', text: 'early' },
    { type: 'preview', text: 42 },
    { type: 'done', data: { id: 'a', content: '' } },
    { type: 'done', data: { content: 'unsaved' } },
  ]) {
    await assert.rejects(readDialogue(splitBytes(JSON.stringify(event)), assert.fail), /прочитать/)
  }
})

test('receiving done cancels an open transport and ignores subsequent previews', async () => {
  let canceled = false
  const body = new ReadableStream({
    start(controller) {
      controller.enqueue(new TextEncoder().encode(
        '\r\n{"type":"done","data":{"id":"b","content":"Итог"}}\r\n{"type":"preview","text":"late"}\n'))
    },
    cancel() { canceled = true },
  })
  assert.equal((await readDialogue(body, assert.fail)).content, 'Итог')
  assert.equal(canceled, true)
})

test('failure to close a stream does not replace the original consumer error', async () => {
  const body = new ReadableStream({
    start(controller) {
      controller.enqueue(new TextEncoder().encode('{"type":"preview","text":"Что?"}\n'))
    },
    cancel() { throw new Error('cancel failed') },
  })
  await assert.rejects(readDialogue(body, () => { throw new Error('preview failed') }), /preview failed/)
})
