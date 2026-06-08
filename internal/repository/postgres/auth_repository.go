package postgres

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type authCodeRepo struct {
	pool *pgxpool.Pool
}

func NewAuthCodeRepository(pool *pgxpool.Pool) repository.AuthCodeRepository {
	return &authCodeRepo{pool: pool}
}

func (r *authCodeRepo) Create(ctx context.Context, code, userID, clientID, redirectURI string, expiresAt time.Time) error {
	query := `
		INSERT INTO auth_codes (code, user_id, client_id, redirect_uri, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query, code, userID, clientID, redirectURI, expiresAt)
	if err != nil {
		return fmt.Errorf("postgres: create auth code: %w", err)
	}
	return nil
}

func (r *authCodeRepo) GetAndConsume(ctx context.Context, code, redirectURI, clientID string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID string
	var storedRedirectURI, storedClientID string
	var expiresAt time.Time
	var used bool

	query := `
		SELECT user_id, redirect_uri, client_id, expires_at, used 
		FROM auth_codes 
		WHERE code = $1 
		FOR UPDATE
	`
	err = tx.QueryRow(ctx, query, code).Scan(&userID, &storedRedirectURI, &storedClientID, &expiresAt, &used)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", entity.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("postgres: get code: %w", err)
	}

	if used {
		return "", fmt.Errorf("%w: code already used", entity.ErrUnauthorized)
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, "DELETE FROM auth_codes WHERE code = $1", code)
		return "", fmt.Errorf("%w: code expired", entity.ErrUnauthorized)
	}
	if storedRedirectURI != redirectURI || storedClientID != clientID {
		return "", fmt.Errorf("%w: redirect_uri or client_id mismatch", entity.ErrValidation)
	}

	_, err = tx.Exec(ctx, "UPDATE auth_codes SET used = TRUE WHERE code = $1", code)
	if err != nil {
		return "", fmt.Errorf("postgres: consume code: %w", err)
	}

	return userID, tx.Commit(ctx)
}
