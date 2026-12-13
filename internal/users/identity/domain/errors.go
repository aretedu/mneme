package domain

import "errors"

var (
	ErrUnauthenticated = errors.New("authentication required")
	ErrLoginExpired    = errors.New("sign-in expired")
	ErrLoginRejected   = errors.New("sign-in rejected by the provider")
	ErrNotFound        = errors.New("not found")
)
