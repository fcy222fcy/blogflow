<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { login } from '../api/auth.js'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await login(username.value, password.value)
    await router.replace(route.query.redirect || '/write')
  } catch (err) {
    error.value = err.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-section">
    <form class="auth-panel" @submit.prevent="submit">
      <div>
        <h1>登录</h1>
        <p class="muted">登录后进入写作工作台。</p>
      </div>

      <label class="field">
        <span>用户名</span>
        <input v-model.trim="username" type="text" autocomplete="username" required />
      </label>

      <label class="field">
        <span>密码</span>
        <input v-model="password" type="password" autocomplete="current-password" required />
      </label>

      <p v-if="error" class="form-error">{{ error }}</p>

      <button class="btn primary auth-submit" type="submit" :disabled="loading">
        {{ loading ? '登录中...' : '登录' }}
      </button>

      <p class="muted auth-switch">
        还没有账号？
        <RouterLink :to="{ path: '/register', query: route.query }">去注册</RouterLink>
      </p>
    </form>
  </section>
</template>
