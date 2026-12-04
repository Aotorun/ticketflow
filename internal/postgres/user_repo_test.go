package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Aotorun/ticketflow/internal/config"
	"github.com/Aotorun/ticketflow/internal/domain"
	"github.com/Aotorun/ticketflow/internal/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setup(t *testing.T) (*pgxpool.Pool, *postgres.UserRepo) {
	t.Helper()
	cfg := config.Load()

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Skipf("no connection to postgres")
	}
	t.Log("postgres connected")

	userRepo := postgres.NewUserRepo(pool)

	t.Cleanup(func() {
		pool.Close()
	})

	return pool, userRepo
}

func TestCreateUser(t *testing.T) {
	pool, userRepo := setup(t)
	ctx := context.Background()
	email := fmt.Sprintf("test-%s@example.com", uuid.New())
	hash := "a"

	id, err := userRepo.CreateUser(ctx, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if id == uuid.Nil {
		t.Fatal("id == uuid.Nil: true")
	}

	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id); err != nil {
			t.Logf("cleanup: %v", err)
		}
	})

	idUpper, err := userRepo.CreateUser(ctx, strings.ToUpper(email), hash)
	if err == nil {
		t.Error("created second user")
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", idUpper); err != nil {
				t.Logf("cleanup: %v", err)
			}
		})
	}
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("create second user: %v", err)
	}
}

func TestGetUser(t *testing.T) {
	ctx := context.Background()
	pool, userRepo := setup(t)
	email := fmt.Sprintf("test-%s@example.com", uuid.New())

	id, err := userRepo.CreateUser(ctx, email, "a")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id); err != nil {
			t.Logf("cleanup: %v", err)
		}
	})

	user, err := userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != id {
		t.Errorf("wrong id, want %s, got %s", id, user.ID)
	}

	userUpper, err := userRepo.GetUserByEmail(ctx, strings.ToUpper(email))
	if err != nil {
		t.Fatal(err)
	}
	if userUpper.ID != id {
		t.Errorf("wrong id, want %s, got %s", id, userUpper.ID)
	}

	_, err = userRepo.GetUserByEmail(ctx, "abc@example.com")
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("wrong error: %s", err)
	}
}
