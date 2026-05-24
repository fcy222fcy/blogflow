import { reactive } from 'vue'

const tokenKey = 'blog-auth-token'
const userKey = 'blog-auth-user'

function readUser() {
  try {
    const raw = localStorage.getItem(userKey)
    return raw ? JSON.parse(raw) : null
  } catch {
    localStorage.removeItem(userKey)
    return null
  }
}

export const authState = reactive({
  token: localStorage.getItem(tokenKey) || '',
  user: readUser(),
})

export function getToken() {
  return authState.token
}

export function hasToken() {
  return Boolean(authState.token)
}

export function setAuth(payload) {
  authState.token = payload.token
  authState.user = payload.user
  localStorage.setItem(tokenKey, payload.token)
  localStorage.setItem(userKey, JSON.stringify(payload.user))
}

export function setUser(user) {
  authState.user = user
  localStorage.setItem(userKey, JSON.stringify(user))
}

export function clearAuth() {
  authState.token = ''
  authState.user = null
  localStorage.removeItem(tokenKey)
  localStorage.removeItem(userKey)
}
