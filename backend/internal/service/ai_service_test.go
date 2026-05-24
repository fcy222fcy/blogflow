package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dtorequest "blogflow/internal/model/dto/request"
)

func TestAIServiceRejectsUnknownAction(t *testing.T) {
	service := NewAIService("http://127.0.0.1:11434", "qwen2.5:7b")

	_, err := service.Assist(context.Background(), dtorequest.AssistRequest{Action: "unknown"})
	if err == nil {
		t.Fatal("expected error for unknown action")
	}
}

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
			Message: ollamaMessage{Content: "improved content"},
		})
	}))
	defer server.Close()

	service := NewAIService(server.URL, "qwen2.5:7b")
	resp, err := service.Assist(context.Background(), dtorequest.AssistRequest{
		Action:  "polish",
		Message: "make it natural",
		Article: dtorequest.AssistArticleContext{
			Category: "tech",
			Title:    "original title",
			Excerpt:  "original excerpt",
			Tags:     []string{"Go", "Vue"},
			Content:  "original body",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Action != "polish" {
		t.Fatalf("unexpected action: %s", resp.Action)
	}
	if resp.Text != "improved content" {
		t.Fatalf("unexpected text: %s", resp.Text)
	}
	if received.Think == nil || *received.Think {
		t.Fatalf("expected qwen thinking to be disabled, got %#v", received.Think)
	}

	body, _ := json.Marshal(received)
	for _, want := range []string{"polish", "original title", "original excerpt", "Go", "Vue", "original body", "make it natural"} {
		if !strings.Contains(strings.ToLower(string(body)), strings.ToLower(want)) {
			t.Fatalf("prompt missing %q in %s", want, string(body))
		}
	}
}

func TestAIServiceRejectsTruncatedOllamaResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ollamaChatResponse{
			Message:    ollamaMessage{Content: "## Heading\n"},
			Done:       true,
			DoneReason: "length",
		})
	}))
	defer server.Close()

	service := NewAIService(server.URL, "qwen2.5:7b")
	_, err := service.Assist(context.Background(), dtorequest.AssistRequest{
		Action: "chat",
		Article: dtorequest.AssistArticleContext{
			Content: "Please write an article with sections.",
		},
	})
	if err == nil {
		t.Fatal("expected truncated response error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "truncated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOptionsForActionGiveLongWritingRoomToFinish(t *testing.T) {
	if got := optionsForAction("chat").NumPredict; got < 700 {
		t.Fatalf("chat num_predict too small: %d", got)
	}
	if got := optionsForAction("structure").NumPredict; got < 900 {
		t.Fatalf("structure num_predict too small: %d", got)
	}
	if got := optionsForAction("continue").NumPredict; got < 900 {
		t.Fatalf("continue num_predict too small: %d", got)
	}
}

func TestAIServiceMapsMissingModelError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "model qwen2.5:7b not found",
		})
	}))
	defer server.Close()

	service := NewAIService(server.URL, "qwen2.5:7b")
	_, err := service.Assist(context.Background(), dtorequest.AssistRequest{
		Action: "title",
		Article: dtorequest.AssistArticleContext{
			Content: "body",
		},
	})
	if err == nil {
		t.Fatal("expected missing model error")
	}
	if !strings.Contains(err.Error(), "ollama pull qwen2.5:7b") {
		t.Fatalf("unexpected error: %v", err)
	}
}
