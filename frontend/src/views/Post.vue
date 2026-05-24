<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { posts as fallbackPosts, categories as fallbackCategories } from '../data/mock.js'
import { fetchCategories, fetchCategoryPosts, fetchPost } from '../api/content.js'

const route = useRoute()
const post = ref(null)
const categories = ref([])
const relatedPosts = ref([])

const labelMap = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.slug, item.label]))
)

async function loadPost(id) {
  try {
    const [categoryData, postData] = await Promise.all([
      fetchCategories(),
      fetchPost(id),
    ])
    categories.value = categoryData
    post.value = postData
    relatedPosts.value = (await fetchCategoryPosts(postData.category))
      .filter((item) => item.id !== postData.id)
      .slice(0, 3)
  } catch {
    categories.value = fallbackCategories
    post.value = fallbackPosts.find((item) => item.id === id) ?? null
    relatedPosts.value = fallbackPosts
      .filter((item) => item.category === post.value?.category && item.id !== post.value?.id)
      .slice(0, 3)
  }
}

onMounted(() => loadPost(route.params.id))
watch(() => route.params.id, (id) => loadPost(id))
</script>

<template>
  <section class="section" v-if="post">
    <div class="post-detail">
      <div class="post-main">
        <div :class="['post-cover', 'post-hero', post.cover]"></div>
        <div class="post-header">
          <span class="tag">{{ labelMap[post.category] || post.category }}</span>
          <h1>{{ post.title }}</h1>
          <div class="post-meta">
            <div class="author">
              <span class="avatar">{{ post.author.slice(0, 1) }}</span>
              <span>{{ post.author }}</span>
            </div>
            <span class="muted">{{ post.time }}</span>
          </div>
          <div class="tag-list">
            <span v-for="tag in post.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
        </div>
        <div class="post-content">
          <p v-for="(para, index) in post.content" :key="index">{{ para }}</p>
        </div>
      </div>

      <aside class="feed-side">
        <div class="side-card">
          <h3>作者信息</h3>
          <div class="author-card">
            <div class="avatar large">{{ post.author.slice(0, 1) }}</div>
            <div>
              <strong>{{ post.author }}</strong>
              <p class="muted">数据库作者 · 文章发布人</p>
            </div>
          </div>
          <RouterLink class="btn compact" :to="`/category/${post.category}`">查看同栏目</RouterLink>
        </div>
        <div class="side-card">
          <h3>相关内容</h3>
          <ul class="salon-list">
            <li v-for="item in relatedPosts" :key="item.id">
              <RouterLink :to="`/post/${item.id}`">{{ item.title }}</RouterLink>
              <span class="muted">{{ item.time }}</span>
            </li>
          </ul>
          <p v-if="relatedPosts.length === 0" class="muted">暂无相关内容。</p>
        </div>
        <div class="side-card nav-card">
          <h3>继续浏览</h3>
          <div class="side-actions">
            <RouterLink class="btn compact" :to="`/category/${post.category}`">同栏目</RouterLink>
            <RouterLink class="btn compact" to="/">返回首页</RouterLink>
          </div>
        </div>
      </aside>
    </div>
  </section>

  <section v-else class="section">
    <div class="empty-state">
      <h2>内容未找到</h2>
      <p class="muted">这篇文章不存在，可能尚未发布或已被移除。</p>
      <RouterLink class="btn" to="/">返回首页</RouterLink>
    </div>
  </section>
</template>
