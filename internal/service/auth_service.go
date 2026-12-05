package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/Aotorun/ticketflow/internal/domain"
	"github.com/google/uuid"
)

var dummyHash = mustHash("dummy-password")

type UserStore interface {
	CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type AuthService struct {
	users    UserStore
	secret   []byte
	tokenTTL time.Duration
}

func NewAuthService(users UserStore, secret []byte, tokenTTL time.Duration) *AuthService {
	return &AuthService{users, secret, tokenTTL}
}

func (svc *AuthService) Register(ctx context.Context, email, password string) (uuid.UUID, error) {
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

	return svc.users.CreateUser(ctx, email, hash)
}

func (svc *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := svc.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			auth.CheckPassword(dummyHash, password)
			return "", domain.ErrInvalidCredentials
		}

		return "", err
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", domain.ErrInvalidCredentials
	}

	return auth.Issue(svc.secret, user.ID, svc.tokenTTL)
}

func mustHash(s string) string {
	hash, err := auth.HashPassword(s)
	if err != nil {
		panic(err)
	}

	return hash
}
