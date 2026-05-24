import { request } from './client.js'
import { clearAuth, setAuth, setUser } from '../auth/session.js'

export async function register(username, password) {
  const data = await request('/api/auth/register', {
    method: 'POST',
    body: { username, password },
  })
  setAuth(data)
  return data
}

export async function login(username, password) {
  const data = await request('/api/auth/login', {
    method: 'POST',
    body: { username, password },
  })
  setAuth(data)
  return data
}

export async function fetchCurrentUser() {
  const user = await request('/api/auth/me')
  setUser(user)
  return user
}

export function logout() {
  clearAuth()
}
