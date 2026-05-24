# Blog Next Tasks Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the current static/mock blog prototype into a working read flow backed by Go APIs, then prepare the write flow for real persistence.

**Architecture:** Keep the existing Vue/Vite frontend and Go/Gin backend boundaries. Add backend content APIs for categories and posts, keep mock data only as a frontend fallback, and wire frontend pages through a small API client so later MySQL persistence does not require page rewrites.

**Tech Stack:** Vue 3, Vue Router 4, Vite, Go 1.23, Gin, Gorm/MySQL, standard Go tests.

---

## Current Baseline

- Backend tests pass with `go test ./...` from `backend`.
- Frontend production build passes with `npm run build` from `frontend`.
- `frontend/src/views/Home.vue` already fetches `/api/home` and falls back to `frontend/src/data/mock.js`.
- `frontend/src/views/Categories.vue`, `frontend/src/views/Category.vue`, and `frontend/src/views/Post.vue` still read directly from `mock.js`.
- Backend currently exposes only `GET /` and `GET /api/home`.

## File Structure

- Create `backend/internal/model/dto/response/content.go` for category, post summary, and post detail response DTOs.
- Create `backend/internal/service/content_interface.go` and `backend/internal/service/content_service.go` for content read operations.
- Create `backend/internal/repository/content_interface.go` and `backend/internal/repository/content_repository.go` for repository methods. Start with deterministic seeded data matching the frontend mock shape; later tasks can move the same interface to MySQL.
- Create `backend/internal/api/v1/content/controller.go` for `GET /api/categories`, `GET /api/categories/:slug/posts`, and `GET /api/posts/:id`.
- Modify `backend/internal/api/router.go` to register content routes.
- Modify `backend/internal/app/app.go` to wire the content repository and service.
- Modify `backend/internal/api/router_test.go` to cover the new routes with a fake content service.
- Create `frontend/src/api/client.js` for unified API envelope handling.
- Create `frontend/src/api/content.js` for content API functions.
- Modify `frontend/src/views/Categories.vue`, `frontend/src/views/Category.vue`, and `frontend/src/views/Post.vue` to fetch real APIs and fall back to `mock.js`.
- Modify `frontend/src/views/Write.vue` to persist drafts in `localStorage` before backend publishing is added.

---

### Task 1: Backend Content DTOs And Repository

**Files:**
- Create: `backend/internal/model/dto/response/content.go`
- Create: `backend/internal/repository/content_interface.go`
- Create: `backend/internal/repository/content_repository.go`
- Test: covered by Task 2 router tests

- [ ] **Step 1: Create content response DTOs**

Create `backend/internal/model/dto/response/content.go`:

```go
package response

type CategoryResponse struct {
	Slug string `json:"slug"`
	Label string `json:"label"`
	Desc string `json:"desc"`
}

type PostSummaryResponse struct {
	ID string `json:"id"`
	Category string `json:"category"`
	Title string `json:"title"`
	Author string `json:"author"`
	Time string `json:"time"`
	Excerpt string `json:"excerpt"`
	Cover string `json:"cover"`
	Tags []string `json:"tags"`
}

type PostDetailResponse struct {
	ID string `json:"id"`
	Category string `json:"category"`
	Title string `json:"title"`
	Author string `json:"author"`
	Time string `json:"time"`
	Excerpt string `json:"excerpt"`
	Cover string `json:"cover"`
	Tags []string `json:"tags"`
	Content []string `json:"content"`
}
```

- [ ] **Step 2: Create repository interface**

Create `backend/internal/repository/content_interface.go`:

```go
package repository

import (
	"context"

	dtoresponse "blog/internal/model/dto/response"
)

type ContentRepository interface {
	ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error)
	ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error)
	GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error)
}
```

- [ ] **Step 3: Create seeded repository implementation**

Create `backend/internal/repository/content_repository.go`:

```go
package repository

import (
	"context"

	dtoresponse "blog/internal/model/dto/response"
	bizerrors "blog/pkg/errors"

	"gorm.io/gorm"
)

type contentRepository struct {
	db *gorm.DB
}

func NewContentRepository(db *gorm.DB) ContentRepository {
	return &contentRepository{db: db}
}

var seededCategories = []dtoresponse.CategoryResponse{
	{Slug: "tech", Label: "技术专栏", Desc: "系统设计、性能优化、工程实践与产品思考。"},
	{Slug: "life", Label: "生活感悟", Desc: "记录日常、城市观察与情绪归档。"},
	{Slug: "poem", Label: "诗词意象", Desc: "古今诗词、意象练习与语言节奏。"},
	{Slug: "events", Label: "创作", Desc: "写作计划、主题共创与线上沙龙。"},
	{Slug: "about", Label: "关于", Desc: "平台愿景、作者生态与写作倡议。"},
}

var seededPosts = []dtoresponse.PostDetailResponse{
	{
		ID: "p1", Category: "life", Title: "把慢生活写成一封信", Author: "林若安",
		Time: "2026-04-07 09:30", Excerpt: "在周末的咖啡馆里，我学会了把情绪拆成小段落，然后轻轻放下。", Cover: "cover-a",
		Tags: []string{"慢生活", "情绪整理", "咖啡馆"},
		Content: []string{
			"我在窗边坐下的时候，城市还没完全醒来。杯子里的咖啡刚好能遮住指尖的寒意。",
			"写作开始之前，我把今天的情绪拆成三件小事：迟到的地铁、午后的光线、朋友的消息。",
			"每一件小事都是一个短句，它们组成了今天最诚实的段落。",
		},
	},
	{
		ID: "p2", Category: "tech", Title: "一次缓存穿透问题的修复记录", Author: "周行",
		Time: "2026-04-06 20:15", Excerpt: "从压测到指标回放，我们用三个拦截点止住了雪崩，过程可复用。", Cover: "cover-b",
		Tags: []string{"缓存", "性能优化", "复盘"},
		Content: []string{
			"这次故障在凌晨出现，缓存击穿导致 DB 负载迅速升高。",
			"我们把热点 key 做了预热，并在入口做了请求合并，最终恢复了稳定。",
			"复盘后新增了两条规则：热点资源的 TTL 分级，以及熔断降级的统一开关。",
		},
	},
	{
		ID: "p3", Category: "poem", Title: "雨后青石小巷的三行诗", Author: "许澄",
		Time: "2026-04-06 10:04", Excerpt: "把雨写成动词，把青石写成韵脚，在小巷里走一遍就有了答案。", Cover: "cover-c",
		Tags: []string{"三行诗", "雨后", "意象"},
		Content: []string{
			"雨把青石洗得更深，像把记忆擦亮。",
			"我在巷口停下，听见水滴落在屋檐上的节拍。",
			"三行诗像脚步一样，短，但有回声。",
		},
	},
}

func (repo *contentRepository) ListCategories(_ context.Context) ([]dtoresponse.CategoryResponse, error) {
	return seededCategories, nil
}

func (repo *contentRepository) ListPostsByCategory(_ context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	posts := make([]dtoresponse.PostSummaryResponse, 0)
	for _, post := range seededPosts {
		if post.Category == slug {
			posts = append(posts, toPostSummary(post))
		}
	}
	return posts, nil
}

func (repo *contentRepository) GetPost(_ context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	for _, post := range seededPosts {
		if post.ID == id {
			result := post
			return &result, nil
		}
	}
	return nil, bizerrors.New(bizerrors.CodeNotFound, "文章不存在")
}

func toPostSummary(post dtoresponse.PostDetailResponse) dtoresponse.PostSummaryResponse {
	return dtoresponse.PostSummaryResponse{
		ID: post.ID, Category: post.Category, Title: post.Title, Author: post.Author,
		Time: post.Time, Excerpt: post.Excerpt, Cover: post.Cover, Tags: post.Tags,
	}
}
```

- [ ] **Step 4: Run backend tests to verify no compile break**

Run: `go test ./...`

Expected: every package reports `ok` or `[no test files]`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/model/dto/response/content.go backend/internal/repository/content_interface.go backend/internal/repository/content_repository.go
git commit -m "feat: add seeded content repository"
```

---

### Task 2: Backend Content Service, Controller, And Router Tests

**Files:**
- Create: `backend/internal/service/content_interface.go`
- Create: `backend/internal/service/content_service.go`
- Create: `backend/internal/api/v1/content/controller.go`
- Modify: `backend/internal/api/router.go`
- Modify: `backend/internal/app/app.go`
- Modify: `backend/internal/api/router_test.go`

- [ ] **Step 1: Create service interface**

Create `backend/internal/service/content_interface.go`:

```go
package service

import (
	"context"

	dtoresponse "blog/internal/model/dto/response"
)

type ContentService interface {
	ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error)
	ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error)
	GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error)
}
```

- [ ] **Step 2: Create service implementation**

Create `backend/internal/service/content_service.go`:

```go
package service

import (
	"context"

	dtoresponse "blog/internal/model/dto/response"
	"blog/internal/repository"
)

type contentService struct {
	contentRepo repository.ContentRepository
}

func NewContentService(contentRepo repository.ContentRepository) ContentService {
	return &contentService{contentRepo: contentRepo}
}

func (svc *contentService) ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error) {
	return svc.contentRepo.ListCategories(ctx)
}

func (svc *contentService) ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	return svc.contentRepo.ListPostsByCategory(ctx, slug)
}

func (svc *contentService) GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	return svc.contentRepo.GetPost(ctx, id)
}
```

- [ ] **Step 3: Add content controller**

Create `backend/internal/api/v1/content/controller.go`:

```go
package content

import (
	"blog/internal/service"
	"blog/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	contentService service.ContentService
}

func NewController(contentService service.ContentService) *Controller {
	return &Controller{contentService: contentService}
}

func (ctrl *Controller) RegisterRoutes(r gin.IRouter) {
	r.GET("/categories", ctrl.ListCategories)
	r.GET("/categories/:slug/posts", ctrl.ListPostsByCategory)
	r.GET("/posts/:id", ctrl.GetPost)
}

func (ctrl *Controller) ListCategories(c *gin.Context) {
	data, err := ctrl.contentService.ListCategories(c.Request.Context())
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, data)
}

func (ctrl *Controller) ListPostsByCategory(c *gin.Context) {
	data, err := ctrl.contentService.ListPostsByCategory(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, data)
}

func (ctrl *Controller) GetPost(c *gin.Context) {
	data, err := ctrl.contentService.GetPost(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, data)
}
```

- [ ] **Step 4: Register controller in router**

Modify `backend/internal/api/router.go` so `NewRouter` accepts both services:

```go
func NewRouter(homeService service.HomeService, contentService service.ContentService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	engine := gin.New()
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	health.NewController().RegisterRoutes(engine)

	apiV1 := engine.Group("/api")
	home.NewController(homeService).RegisterRoutes(apiV1)
	content.NewController(contentService).RegisterRoutes(apiV1)

	return engine
}
```

Also add the import:

```go
import (
	"blog/internal/api/v1/content"
	"blog/internal/api/v1/health"
	"blog/internal/api/v1/home"
	"blog/internal/middleware"
	"blog/internal/service"

	"github.com/gin-gonic/gin"
)
```

- [ ] **Step 5: Wire service in app**

Modify `backend/internal/app/app.go` inside `New()`:

```go
homeRepo := repository.NewHomeRepository(db)
homeSvc := service.NewHomeService(homeRepo)
contentRepo := repository.NewContentRepository(db)
contentSvc := service.NewContentService(contentRepo)

return &App{
	config: cfg,
	logger: log,
	db:     db,
	router: api.NewRouter(homeSvc, contentSvc),
}, nil
```

- [ ] **Step 6: Add fake service and route tests**

Modify `backend/internal/api/router_test.go` by adding a fake content service:

```go
type fakeContentService struct{}

func (f fakeContentService) ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error) {
	return []dtoresponse.CategoryResponse{{Slug: "tech", Label: "技术专栏", Desc: "工程实践"}}, nil
}

func (f fakeContentService) ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	return []dtoresponse.PostSummaryResponse{{ID: "p1", Category: slug, Title: "测试文章", Author: "测试作者"}}, nil
}

func (f fakeContentService) GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	return &dtoresponse.PostDetailResponse{ID: id, Category: "tech", Title: "测试文章", Author: "测试作者", Content: []string{"正文"}}, nil
}
```

Update router construction in existing tests:

```go
router := api.NewRouter(fakeHomeService{}, fakeContentService{})
```

Add these tests:

```go
func TestRouterReturnsCategories(t *testing.T) {
	router := api.NewRouter(fakeHomeService{}, fakeContentService{})
	req := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int `json:"code"`
		Data []dtoresponse.CategoryResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "tech" {
		t.Fatalf("unexpected categories: %#v", body.Data)
	}
}

func TestRouterReturnsCategoryPosts(t *testing.T) {
	router := api.NewRouter(fakeHomeService{}, fakeContentService{})
	req := httptest.NewRequest(http.MethodGet, "/api/categories/tech/posts", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int `json:"code"`
		Data []dtoresponse.PostSummaryResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Category != "tech" {
		t.Fatalf("unexpected posts: %#v", body.Data)
	}
}

func TestRouterReturnsPostDetail(t *testing.T) {
	router := api.NewRouter(fakeHomeService{}, fakeContentService{})
	req := httptest.NewRequest(http.MethodGet, "/api/posts/p1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int `json:"code"`
		Data dtoresponse.PostDetailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body.Data.ID != "p1" || body.Data.Title != "测试文章" {
		t.Fatalf("unexpected post detail: %#v", body.Data)
	}
}
```

- [ ] **Step 7: Run backend tests**

Run: `go test ./...`

Expected: `blog/internal/api` passes and every package reports `ok` or `[no test files]`.

- [ ] **Step 8: Commit**

```bash
git add backend/internal/service/content_interface.go backend/internal/service/content_service.go backend/internal/api/v1/content/controller.go backend/internal/api/router.go backend/internal/app/app.go backend/internal/api/router_test.go
git commit -m "feat: expose content read APIs"
```

---

### Task 3: Frontend API Client

**Files:**
- Create: `frontend/src/api/client.js`
- Create: `frontend/src/api/content.js`

- [ ] **Step 1: Create unified API client**

Create `frontend/src/api/client.js`:

```js
export async function request(path) {
  const response = await fetch(path)
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`)
  }

  const body = await response.json()
  if (body.code !== undefined && body.code !== 0) {
    throw new Error(body.message || 'Request failed')
  }

  return body.data ?? body
}
```

- [ ] **Step 2: Create content API functions**

Create `frontend/src/api/content.js`:

```js
import { request } from './client.js'

export function fetchCategories() {
  return request('/api/categories')
}

export function fetchCategoryPosts(slug) {
  return request(`/api/categories/${encodeURIComponent(slug)}/posts`)
}

export function fetchPost(id) {
  return request(`/api/posts/${encodeURIComponent(id)}`)
}
```

- [ ] **Step 3: Run frontend build**

Run: `npm run build`

Expected: Vite build completes with `✓ built`.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/api/client.js frontend/src/api/content.js
git commit -m "feat: add frontend content api client"
```

---

### Task 4: Frontend Categories And Post Pages Use APIs

**Files:**
- Modify: `frontend/src/views/Categories.vue`
- Modify: `frontend/src/views/Category.vue`
- Modify: `frontend/src/views/Post.vue`

- [ ] **Step 1: Update categories page script**

Replace the `<script setup>` in `frontend/src/views/Categories.vue` with:

```vue
<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { categories as fallbackCategories } from '../data/mock.js'
import { fetchCategories } from '../api/content.js'

const categories = ref(fallbackCategories)

onMounted(async () => {
  try {
    categories.value = await fetchCategories()
  } catch {
    categories.value = fallbackCategories
  }
})
</script>
```

- [ ] **Step 2: Update category detail page script**

Replace the `<script setup>` in `frontend/src/views/Category.vue` with:

```vue
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { categories as fallbackCategories, posts as fallbackPosts } from '../data/mock.js'
import { fetchCategories, fetchCategoryPosts } from '../api/content.js'

const route = useRoute()
const categories = ref(fallbackCategories)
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
```

- [ ] **Step 3: Update post detail page script**

Replace the `<script setup>` in `frontend/src/views/Post.vue` with:

```vue
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { posts as fallbackPosts, categories as fallbackCategories } from '../data/mock.js'
import { fetchCategories, fetchPost } from '../api/content.js'

const route = useRoute()
const post = ref(null)
const categories = ref(fallbackCategories)

const related = computed(() =>
  fallbackPosts.filter((item) => item.category === post.value?.category && item.id !== post.value?.id).slice(0, 3)
)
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
  } catch {
    categories.value = fallbackCategories
    post.value = fallbackPosts.find((item) => item.id === id) ?? null
  }
}

onMounted(() => loadPost(route.params.id))
watch(() => route.params.id, (id) => loadPost(id))
</script>
```

- [ ] **Step 4: Run frontend build**

Run: `npm run build`

Expected: Vite build completes with `✓ built`.

- [ ] **Step 5: Manual browser check**

Run backend and frontend:

```bash
cd backend
go run ./cmd/server
```

```bash
cd frontend
npm run dev -- --host 127.0.0.1
```

Open `http://127.0.0.1:5173/categories`, `http://127.0.0.1:5173/category/tech`, and `http://127.0.0.1:5173/post/p1`.

Expected:
- Categories page renders all category cards.
- Category page renders only posts for the selected category.
- Post detail page renders title, author, tags, and paragraph content.

- [ ] **Step 6: Commit**

```bash
git add frontend/src/views/Categories.vue frontend/src/views/Category.vue frontend/src/views/Post.vue
git commit -m "feat: load content pages from api"
```

---

### Task 5: Write Page Draft Persistence

**Files:**
- Modify: `frontend/src/views/Write.vue`

- [ ] **Step 1: Update imports and draft initialization**

Replace the import and draft declaration in `frontend/src/views/Write.vue` with:

```js
import { ref, computed, onMounted, watch } from 'vue'

const initialDraft = `# 在这里开始你的想法

把今天的灵感写下来，支持 Markdown。

## 小提示
- 用 \`#\` \`##\` 写标题
- 用 \`**加粗**\` 强调关键词
- 用 \`\`代码\`\` 写技术细节

> 写作是让想法落地的一次练习。`

const draftStorageKey = 'blog-write-draft'
const draft = ref(initialDraft)
```

- [ ] **Step 2: Add localStorage loading and saving**

Add this code after `assistantSteps`:

```js
onMounted(() => {
  const saved = localStorage.getItem(draftStorageKey)
  if (saved) {
    draft.value = saved
  }
})

watch(draft, (value) => {
  localStorage.setItem(draftStorageKey, value)
})

function clearDraft() {
  draft.value = initialDraft
  localStorage.removeItem(draftStorageKey)
}
```

- [ ] **Step 3: Wire clear button**

In the toolbar, change:

```vue
<button class="btn">保存草稿</button>
```

to:

```vue
<button class="btn" @click="clearDraft">重置草稿</button>
```

- [ ] **Step 4: Run frontend build**

Run: `npm run build`

Expected: Vite build completes with `✓ built`.

- [ ] **Step 5: Manual browser check**

Open `http://127.0.0.1:5173/write`.

Expected:
- Editing the Markdown text and refreshing keeps the edited draft.
- Clicking `重置草稿` restores the initial draft.
- Preview updates as text changes.

- [ ] **Step 6: Commit**

```bash
git add frontend/src/views/Write.vue
git commit -m "feat: persist write drafts locally"
```

---

### Task 6: Verification And Next Milestone Decision

**Files:**
- No code files changed in this task unless verification exposes a defect.

- [ ] **Step 1: Run backend test suite**

Run from `backend`:

```bash
go test ./...
```

Expected: all packages pass.

- [ ] **Step 2: Run frontend production build**

Run from `frontend`:

```bash
npm run build
```

Expected: Vite build completes with `✓ built`.

- [ ] **Step 3: Smoke test local integration**

Run backend and frontend dev servers, then visit:

- `http://127.0.0.1:5173/`
- `http://127.0.0.1:5173/categories`
- `http://127.0.0.1:5173/category/tech`
- `http://127.0.0.1:5173/post/p1`
- `http://127.0.0.1:5173/write`

Expected:
- No blank pages.
- No uncaught frontend errors in the browser console.
- Home page still works when backend is available and when backend is stopped.
- Categories and post detail pages use backend data when backend is available.

- [ ] **Step 4: Choose the next milestone**

Choose one of these concrete next milestones after the read flow is stable:

- `persistence`: replace seeded repository data with MySQL tables, migrations, and CRUD repository tests.
- `publishing`: add `POST /api/posts`, frontend publish form validation, and draft-to-post conversion.
- `authorship`: add login-free author profiles first, then authentication only if publishing needs identity.
- `ai-editing`: add a backend AI-assist endpoint for title suggestions and tone rewrite after the write page has persisted drafts.

- [ ] **Step 5: Commit verification notes if docs were updated**

If this plan is updated with the chosen milestone, commit:

```bash
git add docs/superpowers/plans/2026-05-09-blog-next-tasks.md
git commit -m "docs: plan next blog milestone"
```

---

## Self-Review

- Spec coverage: The plan continues from the existing prototype and covers the next practical tasks: content APIs, frontend API access, page migration from mocks, draft persistence, and verification.
- Placeholder scan: The plan avoids deferred implementation markers and gives exact files, commands, expected outputs, and code blocks for each code-changing step.
- Type consistency: DTO, repository, service, controller, and frontend API names are consistent across tasks.
