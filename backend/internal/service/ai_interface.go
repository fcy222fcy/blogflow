package service

import (
	"context"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
)

type AIService interface {
	Assist(ctx context.Context, req dtorequest.AssistRequest) (dtoresponse.AssistResponse, error)
}
