package repository

import (
	"context"
	"taskmanager/internal/entity"
)

type TaskRepository interface {
	Create(ctx context.Context, task entity.Task) (entity.Task, error)
	GetByID(ctx context.Context, id string) (entity.Task, error)
	Update(ctx context.Context, id string, updates entity.Task) (entity.Task, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter entity.TaskFilter) ([]entity.Task, int, error)
}
