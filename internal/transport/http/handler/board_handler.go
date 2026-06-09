package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"taskmanager/internal/entity"
	"taskmanager/internal/service"
	"taskmanager/internal/transport/dto"
)

type BoardHandler struct {
	service *service.BoardService
	logger  *slog.Logger
}

func NewBoardHandler(service service.BoardService, logger *slog.Logger) *BoardHandler {
	return &BoardHandler{service: &service, logger: logger}
}

func (h *BoardHandler) GetByProject(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("projectId")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "projectId query parameter is required")
		return
	}

	h.serveBoard(w, r, func(ctx context.Context) (entity.Board, error) {
		return h.service.GetBoardByProject(ctx, projectID)
	})
}

func (h *BoardHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	boardID := r.PathValue("id")
	if boardID == "" {
		h.respondError(w, http.StatusBadRequest, "board id is required")
		return
	}

	h.serveBoard(w, r, func(ctx context.Context) (entity.Board, error) {
		return h.service.GetBoardByID(ctx, boardID)
	})
}

func (h *BoardHandler) serveBoard(
	w http.ResponseWriter,
	r *http.Request,
	loader func(context.Context) (entity.Board, error)) {

	board, err := loader(r.Context())
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(toBoardResponse(board))
}

func toBoardResponse(b entity.Board) dto.BoardResponse {
	columns := make(map[string][]dto.TaskResponse, len(b.Columns))

	for status, tasks := range b.Columns {
		dtoTasks := make([]dto.TaskResponse, 0, len(tasks))
		for _, t := range tasks {
			dtoTasks = append(dtoTasks, dto.ToTaskResponse(t))
		}
		columns[string(status)] = dtoTasks
	}

	return dto.BoardResponse{
		ProjectID: b.ProjectID,
		Columns:   columns,
	}
}

func (h *BoardHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, entity.ErrNotFound):
		h.respondError(w, http.StatusNotFound, "not found")
	case errors.Is(err, entity.ErrValidation):
		h.respondError(w, http.StatusBadRequest, "validation failed")
	case errors.Is(err, entity.ErrForbidden):
		h.respondError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, entity.ErrUnauthorized):
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
	default:
		h.logger.Error("board handler error", "error", err)
		h.respondError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *BoardHandler) respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
