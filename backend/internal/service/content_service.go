package service

import (
	"context"
	"strings"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/internal/repository"
	bizerrors "blogflow/pkg/errors"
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

func (svc *contentService) CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error) {
	req.CategorySlug = strings.TrimSpace(req.CategorySlug)
	req.Title = strings.TrimSpace(req.Title)
	req.Excerpt = strings.TrimSpace(req.Excerpt)
	req.Cover = strings.TrimSpace(req.Cover)
	author = strings.TrimSpace(author)

	if req.CategorySlug == "" {
		return nil, bizerrors.New(bizerrors.CodeBadRequest, "category is required")
	}
	if req.Title == "" {
		return nil, bizerrors.New(bizerrors.CodeBadRequest, "title is required")
	}
	if author == "" {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "login is required")
	}

	content := make([]string, 0, len(req.Content))
	for _, paragraph := range req.Content {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph != "" {
			content = append(content, paragraph)
		}
	}
	if len(content) == 0 {
		return nil, bizerrors.New(bizerrors.CodeBadRequest, "content is required")
	}
	req.Content = content

	tags := make([]string, 0, len(req.Tags))
	seen := map[string]bool{}
	for _, tag := range req.Tags {
		tag = strings.TrimSpace(tag)
		if tag != "" && !seen[tag] {
			tags = append(tags, tag)
			seen[tag] = true
		}
	}
	req.Tags = tags
	if req.Cover == "" {
		req.Cover = "cover-a"
	}
	if req.Excerpt == "" {
		req.Excerpt = content[0]
		if len(req.Excerpt) > 120 {
			req.Excerpt = req.Excerpt[:120]
		}
	}

	return svc.contentRepo.CreatePost(ctx, req, author)
}
