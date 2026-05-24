import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const source = readFileSync(new URL('./Write.vue', import.meta.url), 'utf8')

test('clears the AI input before waiting for the assistant response', () => {
  const clearIndex = source.indexOf("aiMessage.value = ''")
  const requestIndex = source.indexOf('await askWritingAssistant')

  assert.notEqual(clearIndex, -1)
  assert.notEqual(requestIndex, -1)
  assert.ok(clearIndex < requestIndex, 'AI input should clear immediately after submit')
})

test('shows thinking state on the send button while assistant is loading', () => {
  assert.match(source, /aiLoading \? '思考中\.\.\.'/)
})
