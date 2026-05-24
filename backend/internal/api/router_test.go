package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"blogflow/internal/api"
	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/pkg/auth"
)

type fakeHomeService struct {
	payload *dtoresponse.HomeResponse
	err     error
}

func (f fakeHomeService) GetHome(ctx context.Context) (*dtoresponse.HomeResponse, error) {
	return f.payload, f.err
}

type fakeContentService struct{}

func (f fakeContentService) ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error) {
	return []dtoresponse.CategoryResponse{{Slug: "tech", Label: "技术专栏", Desc: "工程实践"}}, nil
}

func (f fakeContentService) ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	return []dtoresponse.PostSummaryResponse{{ID: "p1", Category: slug, Title: "测试文章", Author: "测试作者"}}, nil
}

func (f fakeContentService) GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	return &dtoresponse.PostDetailResponse{
		ID:       id,
		Category: "tech",
		Title:    "测试文章",
		Author:   "测试作者",
		Content:  []string{"正文"},
	}, nil
}

func (f fakeContentService) CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error) {
	return &dtoresponse.PostDetailResponse{
		ID:       "created-post",
		Category: req.CategorySlug,
		Title:    req.Title,
		Author:   author,
		Excerpt:  req.Excerpt,
		Cover:    req.Cover,
		Tags:     req.Tags,
		Content:  req.Content,
	}, nil
}

type fakeAuthService struct{}

func (f fakeAuthService) Register(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error) {
	return &dtoresponse.AuthResponse{
		Token: "registered-token",
		User:  dtoresponse.UserResponse{ID: 1, Username: req.Username},
	}, nil
}

func (f fakeAuthService) Login(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error) {
	return &dtoresponse.AuthResponse{
		Token: "login-token",
		User:  dtoresponse.UserResponse{ID: 2, Username: req.Username},
	}, nil
}

func (f fakeAuthService) CurrentUser(ctx context.Context, userID uint) (*dtoresponse.UserResponse, error) {
	return &dtoresponse.UserResponse{ID: userID, Username: "tester"}, nil
}

type fakeAIService struct{}

func (f fakeAIService) Assist(ctx context.Context, req dtorequest.AssistRequest) (dtoresponse.AssistResponse, error) {
	return dtoresponse.AssistResponse{
		Action: req.Action,
		Text:   "assistant response",
	}, nil
}

func newTestRouter() http.Handler {
	tokenManager := auth.NewTokenManager("test-secret", 24*time.Hour)
	return api.NewRouter(fakeHomeService{}, fakeContentService{}, fakeAuthService{}, fakeAIService{}, tokenManager)
}

func TestRouterReturnsRootHealthText(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "智笔 API 已启动" {
		t.Fatalf("unexpected body: %q", rec.Body.String())
	}
}

func TestRouterReturnsHomeWithUnifiedEnvelope(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret", 24*time.Hour)
	router := api.NewRouter(fakeHomeService{payload: &dtoresponse.HomeResponse{
		Hero: dtoresponse.HeroResponse{
			Title:     "在日常里写出温度，在技术里写出锋芒。",
			Desc:      "desc",
			Pill:      "pill",
			CardTitle: "card",
			CardDesc:  "card desc",
			Bullets:   []string{"生活日记 · 温暖轻读"},
		},
	}}, fakeContentService{}, fakeAuthService{}, fakeAIService{}, tokenManager)
	req := httptest.NewRequest(http.MethodGet, "/api/home", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code    int                      `json:"code"`
		Message string                   `json:"message"`
		Data    dtoresponse.HomeResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body.Code != 0 {
		t.Fatalf("expected code 0, got %d", body.Code)
	}
	if body.Message != "成功" {
		t.Fatalf("expected success message, got %q", body.Message)
	}
	if body.Data.Hero.Title != "在日常里写出温度，在技术里写出锋芒。" {
		t.Fatalf("unexpected hero title: %q", body.Data.Hero.Title)
	}
}

func TestRouterReturnsCategories(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int                            `json:"code"`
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
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/categories/tech/posts", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int                               `json:"code"`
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
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/posts/p1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body struct {
		Code int                            `json:"code"`
		Data dtoresponse.PostDetailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body.Data.ID != "p1" || body.Data.Title != "测试文章" {
		t.Fatalf("unexpected post detail: %#v", body.Data)
	}
}

func TestRouterRegistersUserWithUnifiedEnvelope(t *testing.T) {
	router := newTestRouter()
	body := bytes.NewBufferString(`{"username":"alice","password":"secret123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var responseBody struct {
		Code int                      `json:"code"`
		Data dtoresponse.AuthResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if responseBody.Code != 0 {
		t.Fatalf("expected code 0, got %d", responseBody.Code)
	}
	if responseBody.Data.Token == "" || responseBody.Data.User.Username != "alice" {
		t.Fatalf("unexpected register response: %#v", responseBody.Data)
	}
}

func TestRouterReturnsCurrentUserWithBearerToken(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret", 24*time.Hour)
	token, err := tokenManager.Generate(42, "tester")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	router := api.NewRouter(fakeHomeService{}, fakeContentService{}, fakeAuthService{}, fakeAIService{}, tokenManager)
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var responseBody struct {
		Code int                      `json:"code"`
		Data dtoresponse.UserResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if responseBody.Code != 0 {
		t.Fatalf("expected code 0, got %d", responseBody.Code)
	}
	if responseBody.Data.ID != 42 || responseBody.Data.Username != "tester" {
		t.Fatalf("unexpected current user: %#v", responseBody.Data)
	}
}

func TestRouterRejectsCurrentUserWithoutBearerToken(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var responseBody struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if responseBody.Code != 401 {
		t.Fatalf("expected code 401, got %#v", responseBody)
	}
}

func TestRouterCreatesPostWithBearerToken(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret", 24*time.Hour)
	token, err := tokenManager.Generate(42, "tester")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	router := api.NewRouter(fakeHomeService{}, fakeContentService{}, fakeAuthService{}, fakeAIService{}, tokenManager)
	body := bytes.NewBufferString(`{"category":"tech","title":"真实文章","excerpt":"来自数据库","cover":"cover-b","tags":["工程"],"content":["第一段","第二段"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/posts", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var responseBody struct {
		Code int                            `json:"code"`
		Data dtoresponse.PostDetailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if responseBody.Code != 0 {
		t.Fatalf("expected code 0, got %d", responseBody.Code)
	}
	if responseBody.Data.Author != "tester" || responseBody.Data.Title != "真实文章" {
		t.Fatalf("unexpected created post: %#v", responseBody.Data)
	}
}

func TestRouterRejectsPostCreateWithoutBearerToken(t *testing.T) {
	router := newTestRouter()
	body := bytes.NewBufferString(`{"category":"tech","title":"真实文章","content":["第一段"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/posts", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var responseBody struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if responseBody.Code != 401 {
		t.Fatalf("expected code 401, got %#v", responseBody)
	}
}
