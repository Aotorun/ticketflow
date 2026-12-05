package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/Aotorun/ticketflow/internal/domain"
	"github.com/Aotorun/ticketflow/internal/service"
	"github.com/google/uuid"
)

var _ service.UserStore = (*fakeStore)(nil)

type fakeStore struct {
	users map[string]domain.User
}

func newFakeStore() *fakeStore {
	return &fakeStore{users: map[string]domain.User{}}
}

func (f *fakeStore) CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error) {
	if _, ok := f.users[email]; ok {
		return uuid.Nil, domain.ErrEmailTaken
	}

	id := uuid.New()
	f.users[email] = domain.User{ID: id, Email: email, PasswordHash: passwordHash}

	return id, nil
}

func (f *fakeStore) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	u, ok := f.users[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return u, nil
}

func TestRegisterSuccess(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	svc := service.NewAuthService(store, []byte("test-secret"), time.Hour)

	id, err := svc.Register(ctx, "  User@Example.COM  ", "qwerty123")
	if err != nil {
		t.Fatal(err)
	}
	if id == uuid.Nil {
		t.Error("id is nil")
	}

	user, ok := store.users["user@example.com"]
	if !ok {
		t.Fatalf("user not stored under lower case email, store: %v", store.users)
	}
	if user.PasswordHash == "qwerty123" {
		t.Error("password stored in plain text")
	}
	if !auth.CheckPassword(user.PasswordHash, "qwerty123") {
		t.Error("stored hash does not match password")
	}
}

func TestRegisterInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{"empty email", "", "qwerty123", domain.ErrInvalidEmail},
		{"no at sign", "abc", "qwerty123", domain.ErrInvalidEmail},
		{"short password", "a@b.com", "qwe", auth.ErrPasswordTooShort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeStore()
			svc := service.NewAuthService(store, []byte("test-secret"), time.Hour)

			_, err := svc.Register(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error want %v, got %v", tt.wantErr, err)
			}
			if len(store.users) != 0 {
				t.Errorf("store must stay empty, got %d users", len(store.users))
			}
		})
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	svc := service.NewAuthService(store, []byte("test-secret"), time.Hour)

	if _, err := svc.Register(ctx, "a@b.com", "qwerty123"); err != nil {
		t.Fatal(err)
	}

	_, err := svc.Register(ctx, "A@B.COM", "qwerty123")

	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("error want %v, got %v", domain.ErrEmailTaken, err)
	}
	if len(store.users) != 1 {
		t.Errorf("want 1 user, got %d", len(store.users))
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	svc := service.NewAuthService(store, []byte("test-secret"), time.Hour)

	id, err := svc.Register(ctx, "a@b.com", "qwerty123")
	if err != nil {
		t.Fatal(err)
	}

	token, err := svc.Login(ctx, "a@b.com", "qwerty123")
	if err != nil {
		t.Fatal(err)
	}
	idFromToken, err := auth.Parse([]byte("test-secret"), token)
	if err != nil {
		t.Fatal(err)
	}
	if id != idFromToken {
		t.Errorf("id from token: want %v, got %v", id, idFromToken)
	}

	token2, err := svc.Login(ctx, " A@b.CoM   ", "qwerty123")
	if err != nil {
		t.Fatal(err)
	}
	idFromToken2, err := auth.Parse([]byte("test-secret"), token2)
	if err != nil {
		t.Fatal(err)
	}
	if id != idFromToken2 {
		t.Errorf("id from token: want %v, got %v", id, idFromToken2)
	}

	_, err = svc.Login(ctx, "a@b.com", "qwertu321")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error wrong password: want %v, got %v", domain.ErrInvalidCredentials, err)
	}

	_, err = svc.Login(ctx, "aa@b.com", "qwertu321")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error wrong email: want %v, got %v", domain.ErrInvalidCredentials, err)
	}
}
