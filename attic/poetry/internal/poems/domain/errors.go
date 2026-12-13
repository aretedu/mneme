package domain

import "errors"

var (
	ErrNotFound = errors.New("poem not found")
	ErrInvalid  = errors.New("invalid poem")
	ErrConflict = errors.New("the poem was changed elsewhere: reload it and try again")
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
