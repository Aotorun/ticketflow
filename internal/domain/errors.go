package domain

import "errors"

var (
	ErrNoSeatsAvailable   = errors.New("no seats available")
	ErrSeatNotAvailable   = errors.New("seat not available")
	ErrSeatNotFound       = errors.New("seat not found")
	ErrNotHolder          = errors.New("not holder")
	ErrHoldExpired        = errors.New("hold expired")
	ErrEmailTaken         = errors.New("email already exist")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidCredentials = errors.New("invalid email or password")
)
