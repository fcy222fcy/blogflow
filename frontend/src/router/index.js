import { createRouter, createWebHistory } from 'vue-router'
import Home from '../views/Home.vue'
import Category from '../views/Category.vue'
import Categories from '../views/Categories.vue'
import Post from '../views/Post.vue'
import Write from '../views/Write.vue'
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import { hasToken } from '../auth/session.js'

const routes = [
  { path: '/', name: 'home', component: Home },
  { path: '/categories', name: 'categories', component: Categories },
  { path: '/category/:slug', name: 'category', component: Category },
  { path: '/post/:id', name: 'post', component: Post },
  { path: '/write', name: 'write', component: Write, meta: { requiresAuth: true } },
  { path: '/login', name: 'login', component: Login, meta: { authLayout: true } },
  { path: '/register', name: 'register', component: Register, meta: { authLayout: true } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !hasToken()) {
    return {
      path: '/login',
      query: { redirect: to.fullPath },
    }
  }
})

export default router
