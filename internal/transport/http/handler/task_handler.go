package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"taskmanager/internal/auth"
	"taskmanager/internal/entity"
	"taskmanager/internal/service"
	"taskmanager/internal/transport/dto"
)

type TaskHandler struct {
	service *service.TaskService
	logger  *slog.Logger
}

func NewTaskHandler(service *service.TaskService, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{
		service: service,
		logger:  logger,
	}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается.", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	actorID, err := auth.UserID(ctx)
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	task, err := h.service.CreateTask(ctx, actorID, req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dto.ToTaskResponse(task))
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskId")

	task, err := h.service.GetTask(r.Context(), taskID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dto.ToTaskResponse(task))
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := clampInt(q.Get("page"), 1, 10, 1)
	limit := clampInt(q.Get("limit"), 1, 10, 20)

	var projectID *string
	if pid := q.Get("projectId"); pid != "" {
		projectID = &pid
	}

	var status *entity.TaskStatus
	if st := q.Get("status"); st != "" {
		s := entity.TaskStatus(st)
		if s.IsValid() {
			status = &s
		}
	}

	filter := entity.TaskFilter{
		ProjectID: projectID,
		Status:    status,
		Page:      page,
		Limit:     limit,
	}

	tasks, total, err := h.service.ListTasks(r.Context(), filter)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	resp := dto.PaginatedTasksResponse{
		Items: make([]dto.TaskResponse, 0, len(tasks)),
		Meta:  dto.PaginationMeta{Page: page, Limit: limit, Total: total},
	}
	for _, t := range tasks {
		resp.Items = append(resp.Items, dto.ToTaskResponse(t))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actorID, err := auth.UserID(ctx)
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	taskID := r.PathValue("taskId")

	var req dto.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	task, err := h.service.UpdateTask(ctx, taskID, actorID, req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dto.ToTaskResponse(task))
}

func (h *TaskHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actorID, err := auth.UserID(ctx)
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	taskID := r.PathValue("taskId")

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	task, err := h.service.ChangeStatus(ctx, taskID, actorID, entity.TaskStatus(req.Status))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dto.ToTaskResponse(task))
}

func (h *TaskHandler) respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *TaskHandler) handleServiceError(w http.ResponseWriter, err error) {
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
		h.logger.Error("task handler error", "error", err)
		h.respondError(w, http.StatusInternalServerError, "internal server error")
	}
}

func clampInt(raw string, min, max, defaultVal int) int {
	if raw == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return defaultVal
	}
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
