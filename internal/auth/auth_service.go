package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"
	"taskmanager/pkg/idgen"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repository.UserRepository
	codeRepo repository.AuthCodeRepository
	secret   []byte
	tokenTTL time.Duration
	codeTTL  time.Duration
	log      *slog.Logger
}

func NewAuthService(
	userRepo repository.UserRepository,
	codeRepo repository.AuthCodeRepository,
	secret []byte,
	tokenTTL, codeTTL time.Duration,
	log *slog.Logger,
) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		codeRepo: codeRepo,
		secret:   secret,
		tokenTTL: tokenTTL,
		codeTTL:  codeTTL,
		log:      log,
	}
}

func (s *AuthService) Register(ctx context.Context, login, password string) (*entity.User, error) {
	if login == "" || password == "" {
		return nil, fmt.Errorf("%w: login and password required", entity.ErrValidation)
	}

	_, err := s.userRepo.GetByLogin(ctx, login)
	if err == nil {
		return nil, fmt.Errorf("%w: user already exists", entity.ErrValidation)
	}
	if !errors.Is(err, entity.ErrNotFound) {
		return nil, fmt.Errorf("check user: %w", err)
	}

	// Хеширование пароля
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := entity.User{
		ID:           idgen.NewUUIDGenerator().Generate(),
		Login:        login,
		PasswordHash: hash,
	}

	created, err := s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &entity.User{ID: created.ID, Login: created.Login}, nil
}

func (s *AuthService) Authenticate(ctx context.Context, login, password string) (*entity.User, error) {
	u, err := s.userRepo.GetByLogin(ctx, login)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", entity.ErrUnauthorized)
	}
	if err := bcrypt.CompareHashAndPassword(u.PasswordHash, []byte(password)); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", entity.ErrUnauthorized)
	}
	return &entity.User{ID: u.ID, Login: u.Login}, nil
}

func (s *AuthService) CreateCode(ctx context.Context, userID, clientID, redirectURI string) (string, error) {
	code, err := randomString(32)
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	expiresAt := time.Now().Add(s.codeTTL)

	if err := s.codeRepo.Create(ctx, code, userID, clientID, redirectURI, expiresAt); err != nil {
		return "", fmt.Errorf("create auth code: %w", err)
	}
	return code, nil
}

func (s *AuthService) ExchangeCode(ctx context.Context, code, redirectURI, clientID string) (string, error) {
	userID, err := s.codeRepo.GetAndConsume(ctx, code, redirectURI, clientID)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return "", fmt.Errorf("%w: invalid code", entity.ErrUnauthorized)
		}
		return "", fmt.Errorf("exchange code: %w", err)
	}
	return userID, nil
}

func (s *AuthService) CreateToken(userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    "taskmanager",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.tokenTTL)),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.secret)
}

func (s *AuthService) VerifyToken(tokenStr string) (string, error) {
	s.log.Debug("VerifyToken called", "token_len", len(tokenStr))

	token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			s.log.Warn("unexpected signing method")
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.secret, nil
	})

	if err != nil {
		return "", fmt.Errorf("%w: invalid token", entity.ErrUnauthorized)
	}

	if !token.Valid {
		return "", fmt.Errorf("%w: invalid token", entity.ErrUnauthorized)
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || claims == nil {
		return "", fmt.Errorf("%w: invalid token claims", entity.ErrUnauthorized)
	}

	return claims.Subject, nil
}

func (s *AuthService) GetTokenTTL() time.Duration { return s.tokenTTL }

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
