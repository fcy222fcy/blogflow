package repository

import (
	"context"

	"blogflow/internal/model/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByUsername(ctx context.Context, username string) (*entity.User, error)
	FindByID(ctx context.Context, id uint) (*entity.User, error)
}
