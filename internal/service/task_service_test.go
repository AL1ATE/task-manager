package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"taskmanager/internal/transport/dto"
)

type fakeIDGenerator struct{}

func (g *fakeIDGenerator) Generate() string {
	return "12345678-1234-1234-1234-123456789012"
}

type fakeTaskRepo struct {
	createFn  func(ctx context.Context, task entity.Task) (entity.Task, error)
	getByIDFn func(ctx context.Context, id string) (entity.Task, error)
	updateFn  func(ctx context.Context, id string, task entity.Task) (entity.Task, error)
}

func (f *fakeTaskRepo) Create(ctx context.Context, task entity.Task) (entity.Task, error) {
	return f.createFn(ctx, task)
}

func (f *fakeTaskRepo) GetByID(ctx context.Context, id string) (entity.Task, error) {
	return f.getByIDFn(ctx, id)
}

func (f *fakeTaskRepo) Update(ctx context.Context, id string, task entity.Task) (entity.Task, error) {
	return f.updateFn(ctx, id, task)
}

func (f *fakeTaskRepo) Delete(ctx context.Context, id string) error {
	return nil
}

func (f *fakeTaskRepo) List(ctx context.Context, filter entity.TaskFilter) ([]entity.Task, int, error) {
	return nil, 0, nil
}

var _ repository.TaskRepository = (*fakeTaskRepo)(nil)

type fakeProjectRepo struct {
	getByIDFn func(ctx context.Context, id string) (entity.Project, error)
}

func (f *fakeProjectRepo) Create(ctx context.Context, project entity.Project) (entity.Project, error) {
	return project, nil
}

func (f *fakeProjectRepo) GetByID(ctx context.Context, id string) (entity.Project, error) {
	return f.getByIDFn(ctx, id)
}

func (f *fakeProjectRepo) List(ctx context.Context) ([]entity.Project, error) {
	return nil, nil
}

var _ repository.ProjectRepository = (*fakeProjectRepo)(nil)

func testLogger() *slog.Logger {
	return slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)
}

func TestCreateTaskSuccess(t *testing.T) {
	taskRepo := &fakeTaskRepo{
		createFn: func(ctx context.Context, task entity.Task) (entity.Task, error) {
			return task, nil
		},
	}

	projectRepo := &fakeProjectRepo{
		getByIDFn: func(ctx context.Context, id string) (entity.Project, error) {
			return entity.Project{
				ID:   "project-1",
				Name: "Task Manager",
			}, nil
		},
	}

	service := NewTaskService(
		taskRepo,
		projectRepo,
		testLogger(),
		&fakeIDGenerator{},
	)

	task, err := service.CreateTask(
		context.Background(),
		"user-1",
		dto.CreateTaskRequest{
			Title:     "Write tests",
			ProjectID: "project-1",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if task.Title != "Write tests" {
		t.Fatalf("expected title 'Write tests', got '%s'", task.Title)
	}

	if task.AuthorID != "user-1" {
		t.Fatalf("expected author user-1, got %s", task.AuthorID)
	}
}

func TestCreateTaskValidationError(t *testing.T) {
	taskRepo := &fakeTaskRepo{}

	projectRepo := &fakeProjectRepo{}

	service := NewTaskService(
		taskRepo,
		projectRepo,
		testLogger(),
		&fakeIDGenerator{},
	)

	_, err := service.CreateTask(
		context.Background(),
		"user-1",
		dto.CreateTaskRequest{
			Title: "",
		},
	)

	if err == nil {
		t.Fatal("expected validation error")
	}

	if !errors.Is(err, entity.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCreateTaskProjectNotFound(t *testing.T) {
	taskRepo := &fakeTaskRepo{}

	projectRepo := &fakeProjectRepo{
		getByIDFn: func(ctx context.Context, id string) (entity.Project, error) {
			return entity.Project{}, entity.ErrNotFound
		},
	}

	service := NewTaskService(
		taskRepo,
		projectRepo,
		testLogger(),
		&fakeIDGenerator{},
	)

	_, err := service.CreateTask(
		context.Background(),
		"user-1",
		dto.CreateTaskRequest{
			Title:     "Write tests",
			ProjectID: "unknown-project",
		},
	)

	if err == nil {
		t.Fatal("expected error")
	}
}
