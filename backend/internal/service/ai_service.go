package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
	bizerrors "blogflow/pkg/errors"
)

const defaultAITimeout = 180 * time.Second

type aiService struct {
	baseURL string
	model   string
	client  *http.Client
}

type ollamaChatRequest struct {
	Model     string          `json:"model"`
	Stream    bool            `json:"stream"`
	Think     *bool           `json:"think,omitempty"`
	Messages  []ollamaMessage `json:"messages"`
	Options   ollamaOptions   `json:"options,omitempty"`
	KeepAlive string          `json:"keep_alive,omitempty"`
}

type ollamaOptions struct {
	NumPredict    int     `json:"num_predict,omitempty"`
	NumCtx        int     `json:"num_ctx,omitempty"`
	NumThread     int     `json:"num_thread,omitempty"`
	Temperature   float64 `json:"temperature,omitempty"`
	TopP          float64 `json:"top_p,omitempty"`
	RepeatPenalty float64 `json:"repeat_penalty,omitempty"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatResponse struct {
	Message    ollamaMessage `json:"message"`
	Error      string        `json:"error"`
	Done       bool          `json:"done"`
	DoneReason string        `json:"done_reason"`
}

func NewAIService(baseURL, model string) AIService {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	if strings.TrimSpace(model) == "" {
		model = "qwen3:8b"
	}

	return &aiService{
		baseURL: baseURL,
		model:   strings.TrimSpace(model),
		client:  &http.Client{Timeout: defaultAITimeout},
	}
}

func (svc *aiService) Assist(ctx context.Context, req dtorequest.AssistRequest) (dtoresponse.AssistResponse, error) {
	action := strings.TrimSpace(req.Action)
	if !isAllowedAIAction(action) {
		return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeBadRequest, "unsupported AI action")
	}

	disableThinking := false
	payload := ollamaChatRequest{
		Model:     svc.model,
		Stream:    false,
		Think:     &disableThinking,
		Options:   optionsForAction(action),
		KeepAlive: "30m",
		Messages: []ollamaMessage{
			{
				Role:    "system",
				Content: systemPromptForAction(action),
			},
			{
				Role:    "user",
				Content: buildAssistPrompt(action, req),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return dtoresponse.AssistResponse{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, svc.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return dtoresponse.AssistResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")

	httpResp, err := svc.client.Do(httpReq)
	if err != nil {
		return dtoresponse.AssistResponse{}, mapOllamaTransportError(err)
	}
	defer httpResp.Body.Close()

	var chatResp ollamaChatResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&chatResp); err != nil {
		return dtoresponse.AssistResponse{}, err
	}

	respBytes, _ := json.Marshal(chatResp)
	fmt.Printf("[DEBUG] Ollama response: %s\n", string(respBytes))

	if chatResp.Error != "" {
		if strings.Contains(strings.ToLower(chatResp.Error), "not found") {
			return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeServerError, fmt.Sprintf("model is not installed, run: ollama pull %s", svc.model))
		}
		return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeServerError, chatResp.Error)
	}

	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeServerError, fmt.Sprintf("local AI service returned status %d", httpResp.StatusCode))
	}

	text := strings.TrimSpace(chatResp.Message.Content)
	if chatResp.DoneReason == "length" {
		return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeServerError, "AI response was truncated because the model reached its output limit; try a shorter request or a larger model")
	}
	if text == "" {
		return dtoresponse.AssistResponse{}, bizerrors.New(bizerrors.CodeServerError, "AI returned an empty response; check Ollama or try another model")
	}

	return dtoresponse.AssistResponse{
		Action: action,
		Text:   text,
	}, nil
}

func isAllowedAIAction(action string) bool {
	switch action {
	case "title", "excerpt", "tags", "polish", "continue", "structure", "chat":
		return true
	default:
		return false
	}
}

func systemPromptForAction(action string) string {
	base := "You are a Chinese blog writing assistant. Reply in Chinese only. Do not output thinking. Be direct and useful."
	if action == "chat" || action == "structure" || action == "continue" {
		return base + " If you create section headings, write concrete body content under every heading. Do not stop after an outline."
	}
	return base
}

func buildAssistPrompt(action string, req dtorequest.AssistRequest) string {
	actionInstruction := map[string]string{
		"title":     "Generate 3 specific Chinese titles. Put each title on its own line.",
		"excerpt":   "Generate one Chinese excerpt within 80 Chinese characters.",
		"tags":      "Generate 3 to 6 Chinese tags. Return tags only, separated by Chinese commas.",
		"polish":    "Polish the body. Keep the original meaning, make it clearer and more natural.",
		"continue":  "Continue the existing body with 2 to 4 complete paragraphs in the same style.",
		"structure": "Review the article structure and give actionable revision suggestions. If you add section headings, include body notes under each heading.",
		"chat":      "Answer the user's request using the article context. If asked to write content, produce complete paragraphs, not just headings.",
	}[action]

	article := req.Article
	return fmt.Sprintf(`Task: %s

User request: %s

Article context:
Category: %s
Title: %s
Excerpt: %s
Tags: %s

Body:
%s`, actionInstruction, strings.TrimSpace(req.Message), article.Category, article.Title, article.Excerpt, strings.Join(article.Tags, ", "), trimArticleContent(action, article.Content))
}

func optionsForAction(action string) ollamaOptions {
	numPredict := 700
	numCtx := 3072
	switch action {
	case "title":
		numPredict = 96
		numCtx = 2048
	case "excerpt":
		numPredict = 140
		numCtx = 2048
	case "tags":
		numPredict = 80
		numCtx = 2048
	case "chat":
		numPredict = 800
	case "structure":
		numPredict = 900
	case "continue":
		numPredict = 1000
	case "polish":
		numPredict = 1100
		numCtx = 4096
	}

	return ollamaOptions{
		NumPredict:    numPredict,
		NumCtx:        numCtx,
		NumThread:     8,
		Temperature:   0.3,
		TopP:          0.75,
		RepeatPenalty: 1.05,
	}
}

func trimArticleContent(action, content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}

	switch action {
	case "continue":
		return lastRunes(content, 2200)
	case "polish":
		return firstAndLastRunes(content, 3200, 900)
	case "title", "excerpt", "tags":
		return firstAndLastRunes(content, 1200, 500)
	case "structure":
		return firstAndLastRunes(content, 1800, 700)
	default:
		return firstAndLastRunes(content, 1200, 700)
	}
}

func firstAndLastRunes(text string, first, last int) string {
	runes := []rune(text)
	if len(runes) <= first+last {
		return text
	}
	return string(runes[:first]) + "\n\n...[content truncated for faster local AI response]...\n\n" + string(runes[len(runes)-last:])
}

func lastRunes(text string, count int) string {
	runes := []rune(text)
	if len(runes) <= count {
		return text
	}
	return "[earlier content omitted for faster continuation]\n\n" + string(runes[len(runes)-count:])
}

func mapOllamaTransportError(err error) error {
	message := err.Error()
	if strings.Contains(message, "connection refused") || strings.Contains(message, "No connection could be made") {
		return bizerrors.New(bizerrors.CodeServerError, "local AI service is not running; start Ollama first")
	}
	if strings.Contains(message, "Client.Timeout") || strings.Contains(message, "context deadline exceeded") {
		return bizerrors.New(bizerrors.CodeServerError, "AI response timed out; try again later")
	}
	return err
}
