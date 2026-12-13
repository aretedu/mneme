package domain

import "errors"

var (
	ErrNotFound = errors.New("user not found")
	ErrInvalid  = errors.New("invalid user")
	ErrConflict = errors.New("identity already linked")
	ErrBlocked  = errors.New("account is blocked")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}
