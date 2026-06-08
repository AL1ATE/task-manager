package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
)

type BoardService struct {
	taskRepo repository.TaskRepository
	logger   *slog.Logger
}

func NewBoardService(taskRepo repository.TaskRepository,
	logger *slog.Logger) *BoardService {
	return &BoardService{
		taskRepo: taskRepo,
		logger:   logger,
	}
}

func (s *BoardService) GetBoardByProject(ctx context.Context, projectID string) (entity.Board, error) {
	if strings.TrimSpace(projectID) == "" {
		return entity.Board{}, fmt.Errorf("%w: project id is required", entity.ErrValidation)
	}
	return s.buildBoard(ctx, projectID)
}

func (s *BoardService) GetBoardByID(ctx context.Context, boardID string) (entity.Board, error) {
	if strings.TrimSpace(boardID) == "" {
		return entity.Board{}, fmt.Errorf("%w: board id is required", entity.ErrValidation)
	}
	return s.buildBoard(ctx, boardID)
}

func (s *BoardService) buildBoard(ctx context.Context, projectID string) (entity.Board, error) {
	filter := entity.TaskFilter{
		ProjectID: &projectID,
		Page:      1,
		Limit:     100,
	}

	tasks, _, err := s.taskRepo.List(ctx, filter)
	if err != nil {
		return entity.Board{}, fmt.Errorf("failed to fetch tasks for board: %w", err)
	}

	board := entity.Board{
		ProjectID: projectID,
		Columns:   make(map[entity.TaskStatus][]entity.Task),
	}

	standardStatuses := []entity.TaskStatus{
		entity.StatusTODO, entity.StatusInProgress,
		entity.StatusReview, entity.StatusDone,
	}

	for _, st := range standardStatuses {
		board.Columns[st] = []entity.Task{}
	}

	for _, task := range tasks {
		board.Columns[task.Status] = append(board.Columns[task.Status], task)
	}

	s.logger.DebugContext(ctx, "board built", "id", projectID, "tasks_count", len(tasks))
	return board, nil
}
