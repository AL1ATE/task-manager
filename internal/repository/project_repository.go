package repository

import (
	"context"
	"taskmanager/internal/entity"
)

type ProjectRepository interface {
	Create(ctx context.Context, project entity.Project) (entity.Project, error)
	GetByID(ctx context.Context, id string) (entity.Project, error)
	List(ctx context.Context) ([]entity.Project, error)
}
