package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"taskmanager/internal/transport/dto"
	"taskmanager/pkg/idgen"
	"time"
)

type TaskService struct {
	taskRepo    repository.TaskRepository
	projectRepo repository.ProjectRepository
	logger      *slog.Logger
	idGen       idgen.Generator
}

func NewTaskService(
	taskRepo repository.TaskRepository,
	projectRepo repository.ProjectRepository,
	logger *slog.Logger,
	idGen idgen.Generator,
) *TaskService {
	return &TaskService{
		taskRepo:    taskRepo,
		projectRepo: projectRepo,
		logger:      logger,
		idGen:       idGen,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, authorID string, req dto.CreateTaskRequest) (entity.Task, error) {
	if strings.TrimSpace(req.Title) == "" {
		return entity.Task{}, fmt.Errorf("%w: title is required", entity.ErrValidation)
	}

	proj, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return entity.Task{}, fmt.Errorf("project not found: %w", err)
		}
		s.logger.WarnContext(ctx, "failed to check project", "project_id", req.ProjectID, "error", err)
		return entity.Task{}, fmt.Errorf("failed to check project: %w", err)
	}

	prefix := strings.ToUpper(proj.Name)
	if len(prefix) > 3 {
		prefix = prefix[:3]
	}
	taskNumber := fmt.Sprintf("%s-%s", prefix, s.idGen.Generate()[:8])

	task := entity.Task{
		ID:          s.idGen.Generate(),
		Number:      taskNumber,
		Title:       req.Title,
		Description: req.Description,
		Status:      entity.StatusTODO,
		AuthorID:    authorID,
		AssigneeID:  req.AssigneeID,
		ProjectID:   req.ProjectID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	created, err := s.taskRepo.Create(ctx, task)
	if err != nil {
		return entity.Task{}, fmt.Errorf("failed to persist task: %w", err)
	}

	s.logger.InfoContext(ctx, "task created",
		"task_id", created.ID,
		"number", created.Number,
		"project_id", created.ProjectID,
		"author", created.AuthorID,
	)
	return created, nil
}

func (s *TaskService) GetTask(ctx context.Context, id string) (entity.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return entity.Task{}, err
		}
		return entity.Task{}, fmt.Errorf("failed to fetch task: %w", err)
	}
	return task, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, actorID string, req dto.UpdateTaskRequest) (entity.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return entity.Task{}, err
		}
		return entity.Task{}, fmt.Errorf("failed to fetch task: %w", err)
	}

	isAssignee := task.AssigneeID != nil && *task.AssigneeID == actorID
	if task.AuthorID != actorID && !isAssignee {
		return entity.Task{}, fmt.Errorf("%w: only author or assignee can update task", entity.ErrForbidden)
	}

	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			return entity.Task{}, fmt.Errorf("%w: title cannot be empty", entity.ErrValidation)
		}
		task.Title = *req.Title
	}

	if req.Description != nil {
		task.Description = *req.Description
	}

	if req.AssigneeID != nil {
		task.AssigneeID = req.AssigneeID
	}

	task.UpdatedAt = time.Now().UTC()

	updated, err := s.taskRepo.Update(ctx, id, task)
	if err != nil {
		return entity.Task{}, fmt.Errorf("failed to update task: %w", err)
	}

	s.logger.InfoContext(ctx, "task updated",
		"task_id", id,
		"task_number", task.Number,
		"updated_by", actorID,
		"changes", map[string]interface{}{
			"title":       req.Title,
			"description": req.Description,
			"assignee_id": req.AssigneeID,
		},
	)
	return updated, nil
}

func (s *TaskService) ListTasks(ctx context.Context, filter entity.TaskFilter) ([]entity.Task, int, error) {
	filter.Page = max(filter.Page, 1)
	filter.Limit = min(max(filter.Limit, 1), 100)

	tasks, total, err := s.taskRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list tasks: %w", err)
	}

	s.logger.DebugContext(ctx, "tasks listed",
		"count", len(tasks),
		"total", total,
		"page", filter.Page,
		"project_id", filter.ProjectID,
	)
	return tasks, total, nil
}

func (s *TaskService) ChangeStatus(ctx context.Context, id string, actorID string, newStatus entity.TaskStatus) (entity.Task, error) {
	if !newStatus.IsValid() {
		return entity.Task{}, fmt.Errorf("%w: invalid status '%s'", entity.ErrValidation, newStatus)
	}

	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return entity.Task{}, fmt.Errorf("failed to get task: %w", err)
	}

	isAssignee := task.AssigneeID != nil && *task.AssigneeID == actorID
	if task.AuthorID != actorID && !isAssignee {
		return entity.Task{}, fmt.Errorf("%w: only author or assignee can change status", entity.ErrForbidden)
	}

	oldStatus := task.Status
	task.Status = newStatus
	task.UpdatedAt = time.Now().UTC()

	updated, err := s.taskRepo.Update(ctx, id, task)
	if err != nil {
		return entity.Task{}, fmt.Errorf("failed to change status: %w", err)
	}

	s.logger.InfoContext(ctx, "task status changed",
		"task_id", id,
		"from", oldStatus,
		"to", newStatus,
		"by", actorID,
	)
	return updated, nil
}

func (s *TaskService) Delete(ctx context.Context, id string, actorID string) error {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	if task.AuthorID != actorID {
		return fmt.Errorf("%w: only task author can delete", entity.ErrForbidden)
	}

	if err := s.taskRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	s.logger.InfoContext(ctx, "task deleted",
		"task_id", id,
		"task_number", task.Number,
		"deleted_by", actorID,
	)
	return nil
}
