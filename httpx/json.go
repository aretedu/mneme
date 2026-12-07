package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const contentTypeJSON = "application/json"

func DecodeJSON[T any](w http.ResponseWriter, r *http.Request, maxBytes int64) (T, error) {
	var dst T

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != contentTypeJSON {
		return dst, NewError(http.StatusUnsupportedMediaType, "content type must be application/json")
	}

	if maxBytes <= 0 {
		return dst, errors.New("httpx: max body bytes must be positive")
	}

	if r.Body == nil || r.Body == http.NoBody {
		return dst, NewError(http.StatusBadRequest, "request body is required")
	}

	body := http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&dst); err != nil {
		return *new(T), decodeError(err)
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return *new(T), decodeError(err)
		}

		return *new(T), NewError(http.StatusBadRequest, "body must contain a single JSON object")
	}

	return dst, nil
}

func decodeError(err error) *Error {
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return &Error{Status: http.StatusRequestEntityTooLarge, Message: "request body is too large", Err: err}
	}

	if errors.Is(err, io.EOF) {
		return &Error{Status: http.StatusBadRequest, Message: "request body is required", Err: err}
	}

	return &Error{Status: http.StatusBadRequest, Message: "invalid JSON body", Err: err}
}

func WriteJSON(w http.ResponseWriter, status int, body any) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return err
	}

	h := w.Header()
	h.Set("Content-Type", contentTypeJSON)
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)

	return nil
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
