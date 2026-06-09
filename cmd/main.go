package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"taskmanager/internal/auth"
	"taskmanager/internal/config"
	"taskmanager/internal/db"
	"taskmanager/internal/repository/postgres"
	"taskmanager/internal/service"
	router "taskmanager/internal/transport/http"
	"taskmanager/internal/transport/http/handler"
	"taskmanager/pkg/idgen"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	ctx := context.Background()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	log.Info("starting server")

	cfg := config.LoadConfig()
	log.Info("config loaded",
		"host", cfg.DB.Host,
		"db", cfg.DB.DBName,
		"user", cfg.DB.User,
	)
	log.Debug("auth config",
		"jwt_secret_len", len(cfg.Auth.JWTSecret),
		"jwt_secret_preview", func() string {
			s := cfg.Auth.JWTSecret
			if len(s) > 10 {
				return s[:10] + "..."
			}
			return s
		}(),
	)

	pool, err := db.NewPool(ctx, cfg.DB, log)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("connected to PostgreSQL")

	if err := runMigrations(cfg.DB.DSN()); err != nil {
		log.Error("migrations failed", "error", err)
		os.Exit(1)
	}
	log.Info("migrations applied")

	idGen := idgen.NewUUIDGenerator()

	userRepo := postgres.NewUserRepository(pool)
	taskRepo := postgres.NewTaskRepository(pool)
	projectRepo := postgres.NewProjectRepository(pool)
	codeRepo := postgres.NewAuthCodeRepository(pool)

	authService := auth.NewAuthService(
		userRepo,
		codeRepo,
		[]byte(cfg.Auth.JWTSecret),
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.CodeTTL,
		log,
	)
	taskService := service.NewTaskService(taskRepo, projectRepo, log, idGen)
	projectService := service.NewProjectService(projectRepo, log, idGen)
	boardService := service.NewBoardService(taskRepo, log)

	authHandler, err := handler.NewAuthHandler(authService, log)
	if err != nil {
		log.Error("failed to create auth handler", "error", err)
		os.Exit(1)
	}
	taskHandler := handler.NewTaskHandler(taskService, log)
	projectHandler := handler.NewProjectHandler(projectService, log)
	boardHandler := handler.NewBoardHandler(*boardService, log)

	authMW := auth.Middleware(authService, log)

	router := router.NewRouter(
		authHandler,
		taskHandler,
		projectHandler,
		boardHandler,
		authMW,
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("forced shutdown", "error", err)
		os.Exit(1)
	}

	log.Info("server stopped gracefully")
}

func runMigrations(dsn string) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("create migrate: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
