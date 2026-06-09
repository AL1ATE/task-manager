package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"taskmanager/internal/transport/dto"
	"taskmanager/pkg/idgen"
)

type ProjectService struct {
	repo   repository.ProjectRepository
	logger *slog.Logger
	idGen  idgen.Generator
}

func NewProjectService(
	repo repository.ProjectRepository,
	logger *slog.Logger,
	idGen idgen.Generator) *ProjectService {
	return &ProjectService{
		repo:   repo,
		logger: logger,
		idGen:  idGen,
	}
}

func (s *ProjectService) CreateProject(
	ctx context.Context,
	authorID string,
	req dto.CreateProjectRequest) (entity.Project, error) {

	if strings.TrimSpace(req.Name) == "" {
		return entity.Project{}, fmt.Errorf("%w: project name is required", entity.ErrValidation)

	}

	project := entity.Project{
		ID:          s.idGen.Generate(),
		Name:        req.Name,
		Description: req.Description,
	}

	created, err := s.repo.Create(ctx, project)
	if err != nil {
		return entity.Project{}, fmt.Errorf("failed to persist project: %w", err)
	}

	s.logger.InfoContext(ctx, "project created",
		"project_id", created.ID,
		"owner", authorID,
	)
	return created, nil
}

func (s *ProjectService) ListProjects(ctx context.Context) ([]entity.Project, error) {
	projects, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}

	s.logger.DebugContext(ctx, "projects listed", "count", len(projects))
	return projects, nil
}
