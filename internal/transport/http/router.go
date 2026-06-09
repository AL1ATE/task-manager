package router

import (
	"net/http"
	"taskmanager/internal/transport/http/handler"
)

func NewRouter(
	authHandler *handler.AuthHandler,
	taskHandler *handler.TaskHandler,
	projectHandler *handler.ProjectHandler,
	boardHandler *handler.BoardHandler,
	authMiddleware func(http.Handler) http.Handler,
) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("POST /v1/auth/register", http.HandlerFunc(authHandler.Register))
	mux.Handle("GET /v1/auth/authorize", http.HandlerFunc(authHandler.Authorize))

	// Форма логина
	mux.Handle("GET /v1/auth/login", http.HandlerFunc(authHandler.ShowLogin))
	mux.Handle("POST /v1/auth/login", http.HandlerFunc(authHandler.ProcessLogin))

	// Токен-эндпоинт (обмен кода на токен)
	mux.Handle("POST /v1/auth/token", http.HandlerFunc(authHandler.Token))

	//  Защищённые эндпоинты (требуют Bearer-токен)
	applyAuth := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, authMiddleware(h))
	}

	applyAuth("GET /v1/tasks", taskHandler.List)
	applyAuth("POST /v1/tasks", taskHandler.Create)
	applyAuth("GET /v1/tasks/{taskId}", taskHandler.GetByID)
	applyAuth("PATCH /v1/tasks/{taskId}", taskHandler.Update)
	applyAuth("POST /v1/tasks/{taskId}/status", taskHandler.ChangeStatus)

	applyAuth("GET /v1/projects", projectHandler.List)
	applyAuth("POST /v1/projects", projectHandler.Create)

	applyAuth("GET /v1/board", boardHandler.GetByProject)
	applyAuth("GET /v1/board/{id}", boardHandler.GetByID)

	return mux
}
