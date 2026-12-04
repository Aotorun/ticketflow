package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Aotorun/ticketflow/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool}
}

func (u *UserRepo) CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error) {
	var id uuid.UUID
	err := u.pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id", email, passwordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uniq_users_email" {
			return uuid.Nil, domain.ErrEmailTaken
		}
		return uuid.Nil, fmt.Errorf("create user: %w", err)
	}

	return id, nil
}

func (u *UserRepo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	err := u.pool.QueryRow(ctx, "SELECT id, email, password_hash FROM users WHERE lower(email) = lower($1)", email).Scan(&user.ID, &user.Email, &user.PasswordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrUserNotFound
		}

		return user, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}
