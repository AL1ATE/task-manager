package service

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"taskmanager/pkg/idgen"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo  repository.UserRepository
	idGen idgen.Generator
}

func NewService(repo repository.UserRepository, idGen idgen.Generator) *UserService {
	return &UserService{repo: repo, idGen: idGen}
}

func (s *UserService) Register(ctx context.Context, login string, password string) (entity.User, error) {
	if login == "" || password == "" {
		return entity.User{}, fmt.Errorf("%w: login and password are required", entity.ErrValidation)
	}

	_, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return entity.User{}, fmt.Errorf("%w: login and password are required", entity.ErrValidation)
	}
	if !errors.Is(err, entity.ErrNotFound) {
		return entity.User{}, fmt.Errorf("failed to check login: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, fmt.Errorf("failed to hash password: %w", err)
	}

	user := entity.User{
		ID:           s.idGen.Generate(),
		Login:        login,
		PasswordHash: hash,
	}

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		return entity.User{}, fmt.Errorf("failed to persist user: %w", err)
	}

	return entity.User{ID: created.ID, Login: created.Login}, nil
}

func (s *UserService) Authenticate(ctx context.Context, login string, password string) (*entity.User, error) {
	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, fmt.Errorf("%w: invalid credentials", entity.ErrUnauthorized)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", entity.ErrInvalidCredentials)
	}

	return &entity.User{ID: user.ID, Login: user.Login}, nil
}

func (s *UserService) GetByID(ctx context.Context, id string) (*entity.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return nil, fmt.Errorf("%w: user not found", entity.ErrUnauthorized)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &entity.User{ID: user.ID, Login: user.Login}, nil
}
