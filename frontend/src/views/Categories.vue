<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { categories as fallbackCategories, posts as fallbackPosts } from '../data/mock.js'
import { fetchCategories, fetchCategoryPosts } from '../api/content.js'

const categories = ref([])
const recentPosts = ref([])

const categoryMap = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.slug, item.label]))
)

const visiblePosts = computed(() => recentPosts.value.slice(0, 4))

onMounted(async () => {
  try {
    const categoryData = await fetchCategories()
    categories.value = categoryData
    const postGroups = await Promise.all(
      categoryData.map((item) => fetchCategoryPosts(item.slug))
    )
    recentPosts.value = postGroups.flat()
  } catch {
    categories.value = fallbackCategories
    recentPosts.value = fallbackPosts
  }
})
</script>

<template>
  <section class="section">
    <div class="section-title">
      <div>
        <h2>内容分类</h2>
        <p class="muted">这些栏目来自数据库，文章发布后会按栏目自动归档。</p>
      </div>
    </div>

    <div class="category-grid">
      <RouterLink v-for="item in categories" :key="item.slug" class="category-card" :to="`/category/${item.slug}`">
        <div class="category-chip">{{ item.label }}</div>
        <h3>{{ item.label }}</h3>
        <p>{{ item.desc }}</p>
        <span class="category-link">查看内容 -></span>
      </RouterLink>
    </div>

    <div class="category-overview">
      <div class="overview-feed">
        <div class="section-title compact">
          <div>
            <h2>最近更新</h2>
            <p class="muted">从不同栏目里挑几篇文章，继续往下读不会空着。</p>
          </div>
        </div>

        <RouterLink
          v-for="item in visiblePosts"
          :key="item.id"
          class="mini-post"
          :to="`/post/${item.id}`"
        >
          <span class="tag">{{ categoryMap[item.category] || item.category }}</span>
          <div>
            <h3>{{ item.title }}</h3>
            <p>{{ item.excerpt }}</p>
          </div>
          <span class="muted">{{ item.time }}</span>
        </RouterLink>
      </div>

      <aside class="overview-aside">
        <div class="side-card subtle-card">
          <h3>从一个栏目开始</h3>
          <p class="muted">选择最贴近文章主题的栏目，读者会在首页、分类页和详情页里看到它。</p>
          <RouterLink class="btn compact primary" to="/write">开始写作</RouterLink>
        </div>
        <div class="side-card subtle-card">
          <h3>栏目提示</h3>
          <ul class="check-list">
            <li>技术内容更适合写清场景、过程和结论</li>
            <li>生活记录可以保留细节和情绪</li>
            <li>诗词练习重点放在意象与节奏</li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>
