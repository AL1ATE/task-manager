package repository

import (
	"context"
	"time"
)

type AuthCodeRepository interface {
	Create(ctx context.Context, code string, userID, clientID, redirectURI string, expiresAt time.Time) error
	GetAndConsume(ctx context.Context, code, redirectURI, clientID string) (string, error)
}
