# Local AI Writing Assistant Design

## Goal

Add a minimum viable AI collaboration assistant to the blog writing page. The first version uses a local Ollama model through the Go backend and returns one complete response per request.

## Scope

The first version supports non-streaming writing assistance only. It does not include streaming output, persistent chat history, selected-text editing, or cursor-position insertion.

## User Experience

The write page keeps the existing editor, preview, metadata fields, and publish checks. The right sidebar adds an AI collaboration assistant with quick actions and a chat-style prompt box.

Quick actions:

- Generate title
- Generate excerpt
- Generate tags
- Polish article
- Continue article
- Check structure

The assistant sends the current title, excerpt, tags, category, and draft content as context. The user can review the AI result and manually apply it with scoped buttons such as using it as the title, excerpt, tags, or appending it to the draft.

## Architecture

The frontend calls a protected Go API. The Go API builds a writing-focused prompt and calls the local Ollama chat API at `http://127.0.0.1:11434/api/chat`.

The frontend must not call Ollama directly. Keeping Ollama behind the backend preserves authentication, hides provider details, centralizes prompts, and allows the provider to be replaced later.

```text
frontend/src/views/Write.vue
  -> frontend/src/api/ai.js
    -> POST /api/ai/assist
      -> backend/internal/api/v1/ai/controller.go
        -> backend/internal/service/ai_service.go
          -> Ollama /api/chat
```

## Backend Contract

Endpoint:

```http
POST /api/ai/assist
```

Request:

```json
{
  "action": "polish",
  "message": "Make this article clearer.",
  "article": {
    "category": "tech",
    "title": "Existing title",
    "excerpt": "Existing excerpt",
    "tags": ["Go", "Vue"],
    "content": "Markdown draft"
  }
}
```

Response:

```json
{
  "action": "polish",
  "text": "Assistant result"
}
```

## Configuration

The backend uses defaults that work with a local Ollama installation:

- provider: `ollama`
- base URL: `http://127.0.0.1:11434`
- model: `qwen2.5:7b`
- timeout: `60s`

These values should be configurable through environment variables or the existing config layer where practical.

## Error Handling

If Ollama is not running, the API returns a business error with a user-readable message: `本地 AI 服务未启动，请先启动 Ollama`.

If the model is missing, the API returns: `模型未下载，请先运行 ollama pull qwen2.5:7b`.

If the request times out, the API returns: `AI 响应超时，可以稍后重试或换用更小模型`.

The write page displays these messages in the assistant panel without clearing the draft.

## Testing

Backend tests cover prompt construction, invalid actions, Ollama response parsing, and provider error mapping.

Frontend verification covers building the request payload from the write page state, displaying loading and error states, and applying AI output to title, excerpt, tags, or draft.
