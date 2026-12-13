import assert from 'node:assert/strict'
import test from 'node:test'
import { demoCosts, economicsText, forecast } from '../src/services/economics.ts'
import { readDialogue } from '../src/services/stream.ts'

test('ROI uses all first-year costs and payback uses recurring net benefit', () => {
  const x = forecast(120, demoCosts())
  assert.equal(x.net, 40000)
  assert.equal(x.annual, 300000)
  assert.equal(x.roi, 100 * 300000 / 348000)
  assert.equal(x.payback, 4.5)
  assert.equal(x.balances[0], -180000)
  assert.equal(x.balances[12], x.annual)
  assert.match(economicsText(120, demoCosts()), /86,2%/)
})

test('incomplete inputs, zero cost and no payback are distinct', () => {
  assert.equal(forecast('', demoCosts()), null)
  for (const conversion of [101, -5, '', NaN, Infinity]) assert.equal(forecast(120, { ...demoCosts(), conversion }), null)
  const loss = forecast(120, { ...demoCosts(), conversion: 0 })
  assert.equal(loss.payback, null)
  assert.equal(loss.roi, -100)
  const free = forecast(120, { ...demoCosts(), monthly: 0, upfront: 0 })
  assert.equal(free.roi, null)
  assert.equal(free.payback, 0)
})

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
