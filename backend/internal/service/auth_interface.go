package service

import (
	"context"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
)

type AuthService interface {
	Register(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error)
	Login(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error)
	CurrentUser(ctx context.Context, userID uint) (*dtoresponse.UserResponse, error)
}
