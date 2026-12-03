package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Aotorun/ticketflow/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := []byte("a")
	userID := uuid.New()

	valid, err := auth.Issue(secret, userID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	expired, err := auth.Issue(secret, userID, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	otherSecret, err := auth.Issue([]byte("b"), userID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantCalled bool
	}{
		{"no header", "", http.StatusUnauthorized, false},
		{"wrong scheme", "Basic " + valid, http.StatusUnauthorized, false},
		{"garbage token", "Bearer garbage", http.StatusUnauthorized, false},
		{"tampered token", "Bearer " + valid + "x", http.StatusUnauthorized, false},
		{"wrong secret", "Bearer " + otherSecret, http.StatusUnauthorized, false},
		{"expired token", "Bearer " + expired, http.StatusUnauthorized, false},
		{"valid token", "Bearer " + valid, http.StatusOK, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				called bool
				gotID  uuid.UUID
				gotOK  bool
			)

			r := gin.New()
			r.Use(AuthMiddleware(secret))
			r.GET("/ping", func(c *gin.Context) {
				called = true
				gotID, gotOK = userIDFromContext(c)
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status want %d, got %d", tt.wantStatus, w.Code)
			}
			if called != tt.wantCalled {
				t.Errorf("handler called want %v, got %v", tt.wantCalled, called)
			}
			if tt.wantCalled && (!gotOK || gotID != userID) {
				t.Errorf("user id want %s, got %s (ok=%v)", userID, gotID, gotOK)
			}
		})
	}
}
