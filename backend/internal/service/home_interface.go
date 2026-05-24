package service

import (
	"context"

	dtoresponse "blogflow/internal/model/dto/response"
)

type HomeService interface {
	GetHome(ctx context.Context) (*dtoresponse.HomeResponse, error)
}
