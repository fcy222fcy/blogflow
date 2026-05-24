package repository

import (
	"context"

	dtoresponse "blogflow/internal/model/dto/response"
)

type HomeRepository interface {
	GetHome(ctx context.Context) (*dtoresponse.HomeResponse, error)
}
