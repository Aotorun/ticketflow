package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/Aotorun/ticketflow/internal/domain"
)

func TestHandlingError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{"no seats available", domain.ErrNoSeatsAvailable, http.StatusConflict, "no seats available"},
		{"seat not available", domain.ErrSeatNotAvailable, http.StatusConflict, "seat not available"},
		{"seat not found", domain.ErrSeatNotFound, http.StatusNotFound, "seat not found"},
		{"hold expired", domain.ErrHoldExpired, http.StatusConflict, "hold expired"},
		{"not holder", domain.ErrNotHolder, http.StatusForbidden, "seat is held by another user"},
		{"unknown", errors.New("boom"), http.StatusInternalServerError, "internal error"},
		{"invalid email", domain.ErrInvalidEmail, http.StatusBadRequest, "invalid email"},
		{"long password", auth.ErrPasswordTooLong, http.StatusBadRequest, "password must be 8 to 72 bytes"},
		{"short password", auth.ErrPasswordTooShort, http.StatusBadRequest, "password must be 8 to 72 bytes"},
		{"email taken", domain.ErrEmailTaken, http.StatusConflict, "email already registered"},
		{"invalid credentials", domain.ErrInvalidCredentials, http.StatusUnauthorized, "invalid email or password"},
	}

	for _, tt := range tests {
		for _, wrapped := range []bool{false, true} {
			name := tt.name
			err := tt.err
			if wrapped {
				name += " wrapped"
				err = fmt.Errorf("service: %w", err)
			}

			t.Run(name, func(t *testing.T) {
				code, body := handlingError(err)

				if code != tt.wantCode {
					t.Errorf("code want %d, got %d", tt.wantCode, code)
				}
				if body["error"] != tt.wantMsg {
					t.Errorf("message want %q, got %v", tt.wantMsg, body["error"])
				}
			})
		}
	}
}
