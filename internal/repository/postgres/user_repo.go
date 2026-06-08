package postgres

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepo{pool: pool}
}

func (r *userRepo) Create(ctx context.Context, user entity.User) (entity.User, error) {
	query := `
		INSERT INTO users (id, login, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, login
	`

	var created entity.User
	err := r.pool.QueryRow(
		ctx, query,
		user.ID,
		user.Login,
		user.PasswordHash).Scan(&created.ID, &created.Login)
	if err != nil {
		return entity.User{}, fmt.Errorf("postgres: create user: %w", err)
	}
	return created, nil
}

func (r *userRepo) GetByID(ctx context.Context, id string) (entity.User, error) {
	query := `SELECT id, login, password_hash FROM users WHERE id = $1`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Login, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, entity.ErrNotFound
	}
	if err != nil {
		return entity.User{}, fmt.Errorf("postgres: get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepo) GetByLogin(ctx context.Context, login string) (entity.User, error) {
	query := `SELECT id, login, password_hash FROM users WHERE login = $1`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, login).Scan(&user.ID, &user.Login, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, entity.ErrNotFound
	}
	if err != nil {
		return entity.User{}, fmt.Errorf("postgres: get user by login: %w", err)
	}

	return user, nil
}
