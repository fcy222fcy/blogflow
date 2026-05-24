import { request } from './client.js'

export function askWritingAssistant(payload) {
  return request('/api/ai/assist', {
    method: 'POST',
    body: payload,
  })
}
