import { clearAuth, getToken } from '../auth/session.js'

export async function request(path, options = {}) {
  const headers = new Headers(options.headers || {})
  const token = getToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  let requestBody = options.body
  if (requestBody && typeof requestBody === 'object' && !(requestBody instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
    requestBody = JSON.stringify(requestBody)
  }

  const response = await fetch(path, {
    ...options,
    headers,
    body: requestBody,
  })
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`)
  }

  const responseBody = await response.json()
  if (responseBody.code !== undefined && responseBody.code !== 0) {
    if (responseBody.code === 401 && !path.startsWith('/api/auth/login') && !path.startsWith('/api/auth/register')) {
      clearAuth()
      const redirect = encodeURIComponent(window.location.pathname + window.location.search)
      window.location.assign(`/login?redirect=${redirect}`)
    }
    throw new Error(responseBody.message || 'Request failed')
  }

  return responseBody.data ?? responseBody
}
