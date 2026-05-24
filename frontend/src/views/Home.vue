<script setup>
import { reactive, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import {
  hero,
  featured,
  latest,
  hotTopics,
  salons,
  stats,
  tools,
  columns,
} from '../data/mock.js'

const home = reactive({
  hero,
  featured,
  latest,
  hotTopics,
  salons,
  stats,
  tools,
  columns,
})

onMounted(async () => {
  try {
    const res = await fetch('/api/home')
    if (!res.ok) return
    const data = await res.json()
    if (data.code !== undefined && data.code !== 0) return
    Object.assign(home, data.data ?? data)
  } catch {
    // fallback to local mock
  }
})
</script>

<template>
  <section class="hero">
    <div>
      <h1>{{ home.hero.title }}</h1>
      <p>{{ home.hero.desc }}</p>
      <div class="cta">
        <RouterLink class="btn primary" to="/write">开始写作</RouterLink>
        <RouterLink class="btn" to="/categories">浏览分类</RouterLink>
      </div>
    </div>
    <div class="hero-card">
      <div class="pill">{{ home.hero.pill }}</div>
      <h3>{{ home.hero.cardTitle }}</h3>
      <p>{{ home.hero.cardDesc }}</p>
      <ul>
        <li v-for="line in home.hero.bullets" :key="line">✅ {{ line }}</li>
      </ul>
    </div>
  </section>

  <section class="section">
    <div class="section-title">
      <h2>精选内容</h2>
      <span>最近 7 天热度上升</span>
    </div>
    <div class="cards">
      <article v-for="item in home.featured" :key="item.title" class="card">
        <span class="tag">{{ item.tag }}</span>
        <h3>{{ item.title }}</h3>
        <p>{{ item.desc }}</p>
      </article>
    </div>
  </section>

  <section class="section">
    <div class="section-title">
      <h2>最新动态</h2>
      <span>社区创作者持续更新中</span>
    </div>
    <div class="feed">
      <div class="feed-list">
        <article v-for="item in home.latest" :key="item.title" class="post-card">
          <div :class="['post-cover', item.cover]"></div>
          <div class="post-body">
            <div class="post-meta">
              <span class="tag">{{ item.category }}</span>
              <span class="muted">{{ item.time }}</span>
            </div>
            <RouterLink :to="`/post/${item.id}`">
              <h3>{{ item.title }}</h3>
            </RouterLink>
            <p>{{ item.excerpt }}</p>
            <div class="post-footer">
              <div class="author">
                <span class="avatar">{{ item.author.slice(0, 1) }}</span>
                <span>{{ item.author }}</span>
              </div>
              <div class="metrics">
                <span>赞 {{ item.likes }}</span>
                <span>评 {{ item.comments }}</span>
              </div>
            </div>
          </div>
        </article>
      </div>
      <aside class="feed-side">
        <div class="side-card">
          <h3>热门话题</h3>
          <ul class="topic-list">
            <li v-for="topic in home.hotTopics" :key="topic.label">
              <span>{{ topic.label }}</span>
              <strong>{{ topic.count }}</strong>
            </li>
          </ul>
        </div>
        <div class="side-card">
          <h3>本周沙龙</h3>
          <ul class="salon-list">
            <li v-for="item in home.salons" :key="item.title">
              <span>{{ item.title }}</span>
              <span class="muted">{{ item.time }}</span>
            </li>
          </ul>
          <button class="btn">预约参与</button>
        </div>
      </aside>
    </div>
  </section>

  <section class="section">
    <div class="section-title">
      <h2>社区焦点</h2>
      <span>多元创作者共生</span>
    </div>
    <div class="grid-two">
      <div class="highlight">
        <h3>共创计划：主题月</h3>
        <p>
          每月一个主题，邀请生活记录者、工程师与诗词爱好者共同输出。
          你的文章会被推荐到专题页，获得更多阅读。
        </p>
        <div class="stat">
          <div v-for="item in home.stats" :key="item.label">
            <strong>{{ item.value }}</strong>
            <span>{{ item.label }}</span>
          </div>
        </div>
      </div>
      <div class="highlight">
        <h3>写作工具箱</h3>
        <div class="tools">
          <div v-for="tool in home.tools" :key="tool.title" class="card">
            <span class="tag">{{ tool.tag }}</span>
            <h3>{{ tool.title }}</h3>
            <p>{{ tool.desc }}</p>
          </div>
        </div>
      </div>
    </div>
  </section>

  <section class="section">
    <div class="section-title">
      <h2>栏目导航</h2>
      <span>快速进入你的内容场景</span>
    </div>
    <div class="cards">
      <article v-for="item in home.columns" :key="item.title" class="card">
        <span class="tag">{{ item.tag }}</span>
        <h3>{{ item.title }}</h3>
        <p>{{ item.desc }}</p>
      </article>
    </div>
  </section>
</template>
