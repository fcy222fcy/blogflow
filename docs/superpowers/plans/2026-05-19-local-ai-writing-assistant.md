# Local AI Writing Assistant Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a non-streaming local AI writing assistant for the blog write page using Ollama through the Go backend.

**Architecture:** Vue sends writing context to a protected Go endpoint. The Go service validates the action, builds a writing prompt, calls Ollama's `/api/chat`, and returns a single assistant response. The write page renders quick actions, a prompt input, loading/error states, and apply buttons.

**Tech Stack:** Vue 3, Vite, Go 1.23, Gin, Ollama HTTP API.

---

## File Structure

- Create `backend/internal/model/dto/request/ai.go`: request DTOs for assistant action and article context.
- Create `backend/internal/model/dto/response/ai.go`: response DTO for assistant output.
- Create `backend/internal/service/ai_interface.go`: service interface used by the controller.
- Create `backend/internal/service/ai_service.go`: action validation, prompt construction, Ollama request, and error mapping.
- Create `backend/internal/service/ai_service_test.go`: unit tests for action validation, prompt content, response parsing, and error mapping.
- Create `backend/internal/api/v1/ai/controller.go`: Gin controller for `POST /api/ai/assist`.
- Modify `backend/internal/api/router.go`: register the protected AI route.
- Modify `backend/internal/app/app.go`: construct the AI service and pass it into the router.
- Create `frontend/src/api/ai.js`: frontend API wrapper.
- Modify `frontend/src/views/Write.vue`: add assistant state, quick actions, request handling, result display, and apply buttons.

### Task 1: Backend DTOs and Service Contract

**Files:**
- Create: `backend/internal/model/dto/request/ai.go`
- Create: `backend/internal/model/dto/response/ai.go`
- Create: `backend/internal/service/ai_interface.go`

- [ ] **Step 1: Write DTO files**

```go
package request

type AssistArticleContext struct {
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Excerpt  string   `json:"excerpt"`
	Tags     []string `json:"tags"`
	Content  string   `json:"content"`
}

type AssistRequest struct {
	Action  string               `json:"action" binding:"required"`
	Message string               `json:"message"`
	Article AssistArticleContext `json:"article" binding:"required"`
}
```

```go
package response

type AssistResponse struct {
	Action string `json:"action"`
	Text   string `json:"text"`
}
```

- [ ] **Step 2: Write the service interface**

```go
package service

import (
	"context"
	dtorequest "blog/internal/model/dto/request"
	dtoresponse "blog/internal/model/dto/response"
)

type AIService interface {
	Assist(ctx context.Context, req dtorequest.AssistRequest) (dtoresponse.AssistResponse, error)
}
```

- [ ] **Step 3: Run backend compile check**

Run: `go test ./...`

Expected: FAIL because the new service is not yet wired into implementation tests, or PASS if no implementation references it yet.

### Task 2: AI Service Tests

**Files:**
- Create: `backend/internal/service/ai_service_test.go`

- [ ] **Step 1: Write failing tests**

Write tests for these behaviors:

```go
func TestAIServiceRejectsUnknownAction(t *testing.T) {
	service := NewAIService("http://127.0.0.1:11434", "qwen2.5:7b")
	_, err := service.Assist(context.Background(), request.AssistRequest{Action: "unknown"})
	if err == nil {
		t.Fatal("expected error for unknown action")
	}
}
```

```go
func TestAIServiceSendsArticleContextToOllama(t *testing.T) {
	var received ollamaChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(ollamaChatResponse{
			Message: ollamaMessage{Content: "优化后的内容"},
		})
	}))
	defer server.Close()

	service := NewAIService(server.URL, "qwen2.5:7b")
	resp, err := service.Assist(context.Background(), request.AssistRequest{
		Action:  "polish",
		Message: "更自然一些",
		Article: request.AssistArticleContext{
			Title:   "原标题",
			Excerpt: "原摘要",
			Tags:    []string{"Go", "Vue"},
			Content: "原正文",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "优化后的内容" {
		t.Fatalf("unexpected text: %s", resp.Text)
	}
	body, _ := json.Marshal(received)
	for _, want := range []string{"原标题", "原摘要", "Go", "Vue", "原正文", "更自然一些"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("prompt missing %q in %s", want, string(body))
		}
	}
}
```

- [ ] **Step 2: Run tests and verify RED**

Run: `go test ./internal/service -run AIService -v`

Expected: FAIL because `NewAIService`, `ollamaChatRequest`, and related implementation types do not exist.

### Task 3: AI Service Implementation

**Files:**
- Create: `backend/internal/service/ai_service.go`

- [ ] **Step 1: Implement minimal service**

Implement:

- allowed actions: `title`, `excerpt`, `tags`, `polish`, `continue`, `structure`, `chat`
- `NewAIService(baseURL, model string) AIService`
- `Assist(ctx, req)` validation
- prompt construction with Chinese writing assistant instructions
- `POST {baseURL}/api/chat` with `stream: false`
- parse `message.content`

- [ ] **Step 2: Run service tests and verify GREEN**

Run: `go test ./internal/service -run AIService -v`

Expected: PASS.

### Task 4: Backend Controller and Router

**Files:**
- Create: `backend/internal/api/v1/ai/controller.go`
- Modify: `backend/internal/api/router.go`
- Modify: `backend/internal/app/app.go`

- [ ] **Step 1: Add controller**

Create a controller with `RegisterProtectedRoutes(r gin.IRouter, authMiddleware gin.HandlerFunc)` and `Assist(c *gin.Context)`.

Behavior:

- bind `request.AssistRequest`
- call `AIService.Assist`
- return `response.Success(c, data)`
- return `response.BadRequest(c, "invalid request body")` for invalid JSON
- return `response.BizError(c, err)` for service errors

- [ ] **Step 2: Wire into router and app**

Update router constructor to accept `service.AIService`, then register:

```go
ai.NewController(aiService).RegisterProtectedRoutes(apiV1, middleware.Auth(tokenManager))
```

Update app construction to instantiate:

```go
aiService := service.NewAIService("http://127.0.0.1:11434", "qwen2.5:7b")
```

- [ ] **Step 3: Run backend tests**

Run: `go test ./...`

Expected: PASS. If existing unrelated tests fail, record the failing test names before proceeding.

### Task 5: Frontend API and Write Page UI

**Files:**
- Create: `frontend/src/api/ai.js`
- Modify: `frontend/src/views/Write.vue`

- [ ] **Step 1: Add frontend API wrapper**

```js
import { request } from './client.js'

export function askWritingAssistant(payload) {
  return request('/api/ai/assist', {
    method: 'POST',
    body: payload,
  })
}
```

- [ ] **Step 2: Add assistant state and request handler**

Add state for `aiAction`, `aiMessage`, `aiResult`, `aiError`, and `aiLoading`.

Build article context from current write page state:

```js
{
  category: selectedCategory.value,
  title: title.value,
  excerpt: excerpt.value,
  tags: tagList.value,
  content: draft.value
}
```

- [ ] **Step 3: Add quick actions and result application**

Quick actions call backend with action values: `title`, `excerpt`, `tags`, `polish`, `continue`, `structure`.

Apply buttons:

- title: `title.value = aiResult.value`
- excerpt: `excerpt.value = aiResult.value`
- tags: `tags.value = aiResult.value`
- append: `draft.value = draft.value.trimEnd() + '\n\n' + aiResult.value`
- replace draft: only for polish, after explicit click

- [ ] **Step 4: Run frontend build**

Run: `npm run build`

Expected: PASS.

### Task 6: Manual Integration Verification

**Files:**
- No code files.

- [ ] **Step 1: Start Ollama**

Run:

```powershell
ollama run qwen2.5:7b
```

Expected: model starts. If missing, run `ollama pull qwen2.5:7b`.

- [ ] **Step 2: Start backend**

Run from `backend`:

```powershell
go run cmd/server/main.go
```

Expected: backend starts without panic.

- [ ] **Step 3: Start frontend**

Run from `frontend`:

```powershell
npm run dev -- --host 127.0.0.1
```

Expected: Vite starts and serves the app.

- [ ] **Step 4: Verify assistant in browser**

Open `/write`, log in if needed, enter draft text, click `生成摘要`, and confirm:

- loading state appears
- result appears
- draft is not cleared
- apply-to-excerpt works
- Ollama-not-running error is readable if the local service is stopped

## Plan Self-Review

Spec coverage: all first-version requirements are covered by Tasks 1-6.

Placeholder scan: no deferred implementation placeholders are present.

Type consistency: request/response DTO names and action values match between backend and frontend tasks.

Repository note: `E:\桌面\blog` is not currently a Git repository, so commit steps are intentionally omitted. If the project is later initialized as Git, commit after each task.
