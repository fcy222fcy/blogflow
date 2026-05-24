<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { register } from '../api/auth.js'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  if (password.value !== confirmPassword.value) {
    error.value = '两次输入的密码不一致'
    return
  }

  loading.value = true
  try {
    await register(username.value, password.value)
    await router.replace(route.query.redirect || '/write')
  } catch (err) {
    error.value = err.message || '注册失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-section">
    <form class="auth-panel" @submit.prevent="submit">
      <div>
        <h1>注册</h1>
        <p class="muted">创建账号后即可进入写作工作台。</p>
      </div>

      <label class="field">
        <span>用户名</span>
        <input v-model.trim="username" type="text" autocomplete="username" required />
      </label>

      <label class="field">
        <span>密码</span>
        <input v-model="password" type="password" autocomplete="new-password" minlength="6" required />
      </label>

      <label class="field">
        <span>确认密码</span>
        <input v-model="confirmPassword" type="password" autocomplete="new-password" minlength="6" required />
      </label>

      <p v-if="error" class="form-error">{{ error }}</p>

      <button class="btn primary auth-submit" type="submit" :disabled="loading">
        {{ loading ? '注册中...' : '注册并登录' }}
      </button>

      <p class="muted auth-switch">
        已有账号？
        <RouterLink :to="{ path: '/login', query: route.query }">去登录</RouterLink>
      </p>
    </form>
  </section>
</template>
