package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	secret := []byte("a")

	userID := uuid.New()
	token, err := auth.Issue(secret, userID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := auth.Parse(secret, token)
	if err != nil {
		t.Error(err)
	}

	if userID != parsed {
		t.Errorf("mismatch user: %s, %s", userID, parsed)
	}

	token = "a" + token[1:]
	_, err = auth.Parse(secret, token+"x")
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Errorf("invalid token: want ErrInvalidToken, got %v", err)
	}

	token, err = auth.Issue(secret, userID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.Parse([]byte("b"), token)
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Errorf("wrong secret token: want ErrInvalidToken, got %v", err)
	}

	token, err = auth.Issue(secret, userID, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.Parse(secret, token)
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Errorf("expired token: want ErrInvalidToken, got %v", err)
	}

	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	wrongAlg, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.Parse(secret, wrongAlg)
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Errorf("wrong alg token: want ErrInvalidToken, got %v", err)
	}
}
