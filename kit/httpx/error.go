package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

const (
	internalErrorMessage = "internal server error"

	StatusClientClosedRequest = 499
)

type Error struct {
	Status  int
	Message string
	Err     error
}

func NewError(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}

	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

type HandlerFunc func(http.ResponseWriter, *http.Request) error

type ErrorMapper func(error) *Error

func Handle(fn HandlerFunc, mapErr ErrorMapper) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			WriteError(w, r, err, mapErr)
		}
	})
}

func WriteError(w http.ResponseWriter, r *http.Request, err error, mapErr ErrorMapper) {
	if httpErr := resolve(err, mapErr); httpErr != nil {
		writeErrorBody(w, httpErr.Status, httpErr.Message)
		return
	}

	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		slog.WarnContext(r.Context(), "request canceled by client", "method", r.Method, "path", r.URL.Path, "err", err)
		writeErrorBody(w, StatusClientClosedRequest, "request canceled")

		return
	}

	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeErrorBody(w, http.StatusInternalServerError, internalErrorMessage)
}

func resolve(err error, mapErr ErrorMapper) *Error {
	if httpErr, ok := errors.AsType[*Error](err); ok && validStatus(httpErr.Status) {
		return httpErr
	}

	if mapErr == nil {
		return nil
	}

	if httpErr := mapErr(err); httpErr != nil && validStatus(httpErr.Status) {
		return httpErr
	}

	return nil
}

func validStatus(status int) bool {
	return status >= 400 && status <= 599 && status != http.StatusInternalServerError
}

type errorBody struct {
	Error string `json:"error"`
}

func writeErrorBody(w http.ResponseWriter, status int, message string) {
	if err := WriteJSON(w, status, errorBody{Error: message}); err != nil {
		http.Error(w, internalErrorMessage, http.StatusInternalServerError)
	}
}
