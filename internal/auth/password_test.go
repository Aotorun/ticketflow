package auth

import (
	"errors"
	"testing"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}

	if h == "secret123" {
		t.Errorf("hash matched password")
	}

	if !CheckPassword(h, "secret123") {
		t.Errorf("CheckPassword(h, \"secret123\") want true, got false")
	}

	if CheckPassword(h, "wrong") {
		t.Errorf("CheckPassword(h, \"wrong\") want false, got true")
	}

	h2, err := HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}

	if h == h2 {
		t.Errorf("hashes matched")
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		plain   string
		wantErr error
	}{
		{"short edge", "12345678", nil},
		{"empty", "", ErrPasswordTooShort},
		{"too short", "1234567", ErrPasswordTooShort},
		{"long edge", "123456789012345678901234567890123456789012345678901234567890123456789012", nil},
		{"too long", "1234567890123456789012345678901234567890123456789012345678901234567890123", ErrPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.plain)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
