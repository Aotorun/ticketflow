package service

import (
	"context"
	"strings"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/Aotorun/ticketflow/internal/domain"
	"github.com/google/uuid"
)

type UserStore interface {
	CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type AuthService struct {
	users UserStore
}

func NewAuthService(users UserStore) *AuthService {
	return &AuthService{users}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (uuid.UUID, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.Contains(email, "@") {
		return uuid.Nil, domain.ErrInvalidEmail
	}

	err := auth.ValidatePassword(password)
	if err != nil {
		return uuid.Nil, err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return uuid.Nil, err
	}

	return s.users.CreateUser(ctx, email, hash)
}
