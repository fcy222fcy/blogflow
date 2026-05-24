<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { categories as fallbackCategories, posts as fallbackPosts } from '../data/mock.js'
import { fetchCategories, fetchCategoryPosts } from '../api/content.js'

const route = useRoute()
const categories = ref([])
const list = ref([])

const current = computed(() => categories.value.find((item) => item.slug === route.params.slug))
const others = computed(() => categories.value.filter((item) => item.slug !== route.params.slug))
const labelMap = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.slug, item.label]))
)

async function loadCategory(slug) {
  try {
    const [categoryData, postData] = await Promise.all([
      fetchCategories(),
      fetchCategoryPosts(slug),
    ])
    categories.value = categoryData
    list.value = postData
  } catch {
    categories.value = fallbackCategories
    list.value = fallbackPosts.filter((item) => item.category === slug)
  }
}

onMounted(() => loadCategory(route.params.slug))
watch(() => route.params.slug, (slug) => loadCategory(slug))
</script>

<template>
  <section class="section">
    <div class="section-title">
      <div>
        <h2>{{ current?.label || '栏目未找到' }}</h2>
        <p class="muted" v-if="current">{{ current.desc }}</p>
        <p class="muted" v-else>请从导航选择其他栏目。</p>
      </div>
      <RouterLink class="btn" to="/">返回首页</RouterLink>
    </div>

    <div class="category-layout">
      <div class="category-list">
        <article v-for="item in list" :key="item.id" class="post-card">
          <div :class="['post-cover', item.cover]"></div>
          <div class="post-body">
            <div class="post-meta">
              <span class="tag">{{ labelMap[item.category] || item.category }}</span>
              <span class="muted">{{ item.time }}</span>
            </div>
            <h3>{{ item.title }}</h3>
            <p>{{ item.excerpt }}</p>
            <div class="post-footer">
              <div class="author">
                <span class="avatar">{{ item.author.slice(0, 1) }}</span>
                <span>{{ item.author }}</span>
              </div>
              <RouterLink class="btn" :to="`/post/${item.id}`">阅读</RouterLink>
            </div>
          </div>
        </article>

        <div v-if="list.length === 0" class="empty-state">
          <h2>这个栏目还没有文章</h2>
          <p class="muted">登录后可以从写作工作台发布第一篇内容。</p>
          <RouterLink class="btn primary" to="/write">去写作</RouterLink>
        </div>
      </div>

      <aside class="feed-side">
        <div class="side-card">
          <h3>其他栏目</h3>
          <ul class="topic-list">
            <li v-for="item in others" :key="item.slug">
              <RouterLink :to="`/category/${item.slug}`">{{ item.label }}</RouterLink>
              <span class="muted">{{ item.slug }}</span>
            </li>
          </ul>
        </div>
        <div class="side-card">
          <h3>写作建议</h3>
          <p class="muted">从一个真实问题或一次观察开始，补充场景、过程和结论。</p>
          <RouterLink class="btn compact" to="/write">写一篇</RouterLink>
        </div>
      </aside>
    </div>
  </section>
</template>
