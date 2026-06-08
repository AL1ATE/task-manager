package repository

import (
	"context"
	"taskmanager/internal/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user entity.User) (entity.User, error)
	GetByID(ctx context.Context, id string) (entity.User, error)
	GetByLogin(ctx context.Context, login string) (entity.User, error)
}
