package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

type ContextKey struct{}

var UserIDKey = &ContextKey{}

func UserID(ctx context.Context) (string, error) {
	id, ok := ctx.Value(UserIDKey).(string)
	if !ok || id == "" {
		return "", fmt.Errorf("user not authenticated")
	}
	return id, nil
}

func Middleware(service *AuthService, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)

			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				logger.Warn("invalid auth header format", "path", r.URL.Path)
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			userID, err := service.VerifyToken(parts[1])

			if err != nil {
				logger.Warn("token rejected", "error", err.Error())
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			logger.Info("user authenticated", "user_id", userID, "path", r.URL.Path)
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
