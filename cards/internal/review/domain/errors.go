package domain

import "errors"

var (
	ErrCardNotFound = errors.New("card not found")
	ErrInvalid      = errors.New("invalid review")
	ErrDeckNotFound = errors.New("deck not found")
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
