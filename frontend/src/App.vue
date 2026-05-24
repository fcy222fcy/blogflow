<script setup>
import { computed, onMounted } from 'vue'
import { RouterView, RouterLink, useRoute, useRouter } from 'vue-router'
import { fetchCurrentUser, logout } from './api/auth.js'
import { authState, hasToken } from './auth/session.js'
import { brand, nav } from './data/mock.js'

const route = useRoute()
const router = useRouter()
const isAuthLayout = computed(() => Boolean(route.meta.authLayout))

onMounted(async () => {
  if (!hasToken()) return
  try {
    await fetchCurrentUser()
  } catch {
    logout()
  }
})

function handleLogout() {
  logout()
  if (route.meta.requiresAuth) {
    router.replace({ path: '/login', query: { redirect: route.fullPath } })
  }
}
</script>

<template>
  <div class="page">
    <header v-if="!isAuthLayout">
      <div class="logo">
        <div>◎</div>
        <span>{{ brand }}</span>
      </div>
      <nav class="nav">
        <RouterLink v-for="item in nav" :key="item.label" :to="item.to">{{ item.label }}</RouterLink>
      </nav>
      <div class="actions">
        <template v-if="authState.user">
          <span class="user-chip">{{ authState.user.username }}</span>
          <button class="btn" type="button" @click="handleLogout">退出</button>
        </template>
        <RouterLink v-else class="btn" to="/login">登录</RouterLink>
      </div>
    </header>

    <RouterView />

    <footer v-if="!isAuthLayout" class="footer">
      <div>{{ brand }} · 让文字连接彼此</div>
      <div>隐私 · 规则 · 投稿规范 · 联系我们</div>
    </footer>
  </div>
</template>
