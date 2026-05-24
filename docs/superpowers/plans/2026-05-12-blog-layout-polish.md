# Blog Layout Polish Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Refine the categories, category detail, post detail, and write pages so the current warm card style feels complete and proportional.

**Architecture:** Keep the change frontend-only. Update the affected Vue views for structure and derived display data, then add shared utility styles in `frontend/src/style.css` for compact sidebar actions, overview feed cards, and publishing checklist rows.

**Tech Stack:** Vue 3 single-file components, Vue Router, Vite, shared CSS.

---

## File Structure

- Modify `frontend/src/views/Categories.vue`: load categories and recent posts, then render a mixed lower section with recent article previews and guidance cards.
- Modify `frontend/src/views/Category.vue`: keep existing data flow, but use compact sidebar actions for "write one" and related actions.
- Modify `frontend/src/views/Post.vue`: integrate "return home" into a compact navigation card instead of a large single-button card.
- Modify `frontend/src/views/Write.vue`: replace implementation-facing header wording, compute checklist state, and render a clearer publish check panel.
- Modify `frontend/src/style.css`: add compact button, overview layout, mini post list, publish checklist, and responsive rules.

## Task 1: Categories Overview Lower Section

**Files:**
- Modify: `frontend/src/views/Categories.vue`
- Modify: `frontend/src/style.css`

- [ ] **Step 1: Inspect current categories data paths**

Run: `Get-Content -LiteralPath 'frontend\src\views\Categories.vue'`

Expected: The page currently imports `fallbackCategories`, fetches categories on mount, and renders only `.category-grid`.

- [ ] **Step 2: Add recent post data**

In `frontend/src/views/Categories.vue`, import fallback posts and content API helpers:

```js
import { categories as fallbackCategories, posts as fallbackPosts } from '../data/mock.js'
import { fetchCategories, fetchCategoryPosts } from '../api/content.js'
```

Add:

```js
const recentPosts = ref([])
const categoryMap = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.slug, item.label]))
)
const visiblePosts = computed(() => recentPosts.value.slice(0, 4))
```

Update the mounted handler so it fills both categories and recent posts. Fetch category posts per category and flatten the results; fall back to `fallbackPosts`.

- [ ] **Step 3: Render the mixed lower section**

Below `.category-grid`, add:

```vue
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
      <p class="muted">选择最贴近文章主题的栏目，后续读者会在首页、分类页和详情页里看到它。</p>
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
```

- [ ] **Step 4: Add CSS for overview layout**

In `frontend/src/style.css`, add `.category-overview`, `.overview-feed`, `.overview-aside`, `.mini-post`, `.section-title.compact`, `.subtle-card`, and `.check-list` styles. Keep cards at 22px radius to match current style.

- [ ] **Step 5: Verify build**

Run: `npm run build` from `frontend`.

Expected: Vite build succeeds.

## Task 2: Compact Sidebar Actions

**Files:**
- Modify: `frontend/src/views/Category.vue`
- Modify: `frontend/src/views/Post.vue`
- Modify: `frontend/src/style.css`

- [ ] **Step 1: Update category detail sidebar action**

In `frontend/src/views/Category.vue`, change the writing suggestion action:

```vue
<RouterLink class="btn compact" to="/write">写一篇</RouterLink>
```

Keep the empty-state primary action larger because it is the main content state action.

- [ ] **Step 2: Update post detail side actions**

In `frontend/src/views/Post.vue`, change the category navigation button to:

```vue
<RouterLink class="btn compact" :to="`/category/${post.category}`">查看同栏目</RouterLink>
```

Replace the final single-button card with a navigation card:

```vue
<div class="side-card nav-card">
  <h3>继续浏览</h3>
  <div class="side-actions">
    <RouterLink class="btn compact" :to="`/category/${post.category}`">同栏目</RouterLink>
    <RouterLink class="btn compact" to="/">返回首页</RouterLink>
  </div>
</div>
```

- [ ] **Step 3: Add compact action CSS**

In `frontend/src/style.css`, add:

```css
.btn.compact {
  min-height: 34px;
  padding: 7px 12px;
  font-size: 13px;
}

.side-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.nav-card {
  gap: 12px;
}
```

- [ ] **Step 4: Verify build**

Run: `npm run build` from `frontend`.

Expected: Vite build succeeds.

## Task 3: Write Page Publishing Panel

**Files:**
- Modify: `frontend/src/views/Write.vue`
- Modify: `frontend/src/style.css`

- [ ] **Step 1: Add checklist computed data**

In `frontend/src/views/Write.vue`, add:

```js
const publishChecks = computed(() => [
  { label: '栏目', ok: Boolean(selectedCategory.value), detail: selectedCategory.value ? '已选择' : '请选择栏目' },
  { label: '标题', ok: Boolean(title.value.trim()), detail: title.value.trim() || '还没有标题' },
  { label: '摘要', ok: Boolean(excerpt.value.trim()), detail: excerpt.value.trim() ? '已填写' : '可留空，建议补一句导读' },
  { label: '标签', ok: tagList.value.length > 0, detail: tagList.value.length ? `${tagList.value.length} 个标签` : '可用逗号分隔' },
  { label: '正文', ok: paragraphs.value.length > 0, detail: `${paragraphs.value.length} 段正文` },
])
```

- [ ] **Step 2: Replace article information header wording**

Change the meta panel header secondary text from the implementation-facing database phrase to:

```vue
<span class="muted">用于分类与展示</span>
```

- [ ] **Step 3: Replace publish check sidebar markup**

Replace the current `.ai-panel` contents with three sections:

```vue
<aside class="ai-panel publish-panel">
  <div class="panel-header flush">
    <h3>发布检查</h3>
    <span class="muted">发布前</span>
  </div>
  <div class="ai-section">
    <h4>建议</h4>
    <ul class="tip-list">
      <li v-for="item in suggestions" :key="item">{{ item }}</li>
    </ul>
  </div>
  <div class="ai-section">
    <h4>检查项</h4>
    <div class="publish-checks">
      <div v-for="item in publishChecks" :key="item.label" class="check-row">
        <span :class="['check-dot', { ok: item.ok }]"></span>
        <div>
          <strong>{{ item.label }}</strong>
          <span class="muted">{{ item.detail }}</span>
        </div>
      </div>
    </div>
  </div>
  <div class="ai-section summary-box">
    <h4>即将写入</h4>
    <dl>
      <div><dt>栏目</dt><dd>{{ selectedCategory || '未选择' }}</dd></div>
      <div><dt>标签</dt><dd>{{ tagList.length }}</dd></div>
      <div><dt>正文</dt><dd>{{ paragraphs.length }} 段</dd></div>
    </dl>
  </div>
</aside>
```

- [ ] **Step 4: Add publish panel CSS**

In `frontend/src/style.css`, add styles for `.publish-panel`, `.panel-header.flush`, `.tip-list`, `.publish-checks`, `.check-row`, `.check-dot`, `.summary-box`, and summary `dl`.

- [ ] **Step 5: Verify build**

Run: `npm run build` from `frontend`.

Expected: Vite build succeeds.

## Task 4: Responsive And Visual Verification

**Files:**
- Modify only if build or browser inspection reveals a layout defect.

- [ ] **Step 1: Start or reuse the Vite dev server**

Run from `frontend`: `npm run dev -- --host 127.0.0.1`

Expected: Server prints a localhost URL, usually `http://127.0.0.1:5173/`.

- [ ] **Step 2: Inspect affected routes**

Open:

- `/categories`
- `/category/tech`
- `/post/p1`
- `/write`

Expected: No oversized sidebar buttons, no empty category overview below the category cards, and no database-facing wording on the write page.

- [ ] **Step 3: Build final production bundle**

Run from `frontend`: `npm run build`

Expected: Vite build succeeds without errors.

## Notes

This workspace is not a git repository, so commit steps are intentionally omitted. If git is initialized later, commit all touched files together with the design and plan documents.
