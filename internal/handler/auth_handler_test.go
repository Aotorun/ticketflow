package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Aotorun/ticketflow/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeAuth struct {
	registerID    uuid.UUID
	registerErr   error
	token         string
	loginErr      error
	registerCalls int
	loginCalls    int
}

func (f *fakeAuth) Register(ctx context.Context, email, password string) (uuid.UUID, error) {
	f.registerCalls++
	return f.registerID, f.registerErr
}

func (f *fakeAuth) Login(ctx context.Context, email, password string) (string, error) {
	f.loginCalls++
	return f.token, f.loginErr
}

func postJSON(r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthHandlerLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	valid := `{"email":"a@b.com","password":"qwerty123"}`

	tests := []struct {
		name      string
		body      string
		token     string
		loginErr  error
		wantCode  int
		wantToken string
		wantCalls int
	}{
		{"success", valid, "tok", nil, http.StatusOK, "tok", 1},
		{"invalid credentials", valid, "", domain.ErrInvalidCredentials, http.StatusUnauthorized, "", 1},
		{"internal error", valid, "", errors.New("boom"), http.StatusInternalServerError, "", 1},
		{"missing password", `{"email":"a@b.com"}`, "", nil, http.StatusBadRequest, "", 0},
		{"broken json", `{`, "", nil, http.StatusBadRequest, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeAuth{token: tt.token, loginErr: tt.loginErr}
			r := gin.New()
			r.POST("/auth/login", NewAuthHandler(fake).Login)

			w := postJSON(r, "/auth/login", tt.body)

			if w.Code != tt.wantCode {
				t.Errorf("code want %d, got %d", tt.wantCode, w.Code)
			}
			if fake.loginCalls != tt.wantCalls {
				t.Errorf("service calls want %d, got %d", tt.wantCalls, fake.loginCalls)
			}

			if tt.wantToken != "" {
				var m map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
					t.Fatalf("bad json: %v", err)
				}
				if m["token"] != tt.wantToken {
					t.Errorf("token want %q, got %q", tt.wantToken, m["token"])
				}
			}
		})
	}
}

func TestAuthHandlerRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	valid := `{"email":"a@b.com","password":"qwerty123"}`
	id := uuid.New()

	tests := []struct {
		name        string
		body        string
		registerErr error
		wantCode    int
		wantID      string
		wantCalls   int
	}{
		{"success", valid, nil, http.StatusCreated, id.String(), 1},
		{"email taken", valid, domain.ErrEmailTaken, http.StatusConflict, "", 1},
		{"invalid email", valid, domain.ErrInvalidEmail, http.StatusBadRequest, "", 1},
		{"missing email", `{"password":"qwerty123"}`, nil, http.StatusBadRequest, "", 0},
		{"broken json", `{`, nil, http.StatusBadRequest, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeAuth{registerID: id, registerErr: tt.registerErr}
			r := gin.New()
			r.POST("/auth/register", NewAuthHandler(fake).Register)

			w := postJSON(r, "/auth/register", tt.body)

			if w.Code != tt.wantCode {
				t.Errorf("code want %d, got %d", tt.wantCode, w.Code)
			}
			if fake.registerCalls != tt.wantCalls {
				t.Errorf("service calls want %d, got %d", tt.wantCalls, fake.registerCalls)
			}

			if tt.wantID != "" {
				var m map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
					t.Fatalf("bad json: %v", err)
				}
				if m["id"] != tt.wantID {
					t.Errorf("id want %q, got %q", tt.wantID, m["id"])
				}
			}
		})
	}
}
