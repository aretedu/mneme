package domain

import "errors"

var (
	ErrNotFound = errors.New("deck not found")
	ErrInvalid  = errors.New("invalid deck")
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
