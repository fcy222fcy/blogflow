package service

import (
	"context"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
)

type ContentService interface {
	ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error)
	ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error)
	GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error)
	CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error)
}
