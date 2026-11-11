package rest

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	transfer usecase.Transfer
	limits   format.Limits
}

func NewHandler(transfer usecase.Transfer, limits format.Limits) *Handler {
	return &Handler{transfer: transfer, limits: limits}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("POST /api/decks/import", handle(h.importDeck))
	mux.Handle("GET /api/decks/{id}/export", handle(h.exportDeck))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type importedResponse struct {
	DeckID  uuid.UUID `json:"deckId"`
	Cards   int       `json:"cards"`
	Created bool      `json:"created"`
}

func (h *Handler) importDeck(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f, err := usecase.ParseFormat(q.Get("format"))
	if err != nil {
		return err
	}
	var opts usecase.ImportOptions
	if raw := q.Get("deckId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil() {
			return httpx.NewError(http.StatusBadRequest, "invalid deck id")
		}
		opts.DeckID = &id
	}
	opts.Name = q.Get("name")

	limit := h.limits.MaxTextBytes
	if f == usecase.ZIP {
		limit = h.limits.MaxArchiveBytes
	}
	if r.ContentLength > limit {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "the file is too large")
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if maxErr, ok := errors.AsType[*http.MaxBytesError](err); ok && maxErr != nil {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "the file is too large")
	}
	if err != nil {
		return httpx.NewError(http.StatusBadRequest, "the upload was interrupted")
	}
	if len(raw) == 0 {
		return httpx.NewError(http.StatusBadRequest, "the file is empty")
	}

	imported, err := h.transfer.Import(r.Context(), userID, f, raw, opts)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusCreated, importedResponse{DeckID: imported.DeckID, Cards: imported.Cards, Created: imported.Created})
}

func (h *Handler) exportDeck(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	deckID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return usecase.ErrNotFound
	}
	f, err := usecase.ParseFormat(r.URL.Query().Get("format"))
	if err != nil {
		return err
	}
	export, err := h.transfer.Export(r.Context(), userID, deckID, f)
	if err != nil {
		return err
	}

	header := w.Header()
	header.Set("Content-Type", export.ContentType)
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": export.Filename}))
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if err := export.Write(w); err != nil {
		slog.WarnContext(r.Context(), "export interrupted", "deck_id", deckID.String(), "format", string(f), "err", err)
	}
	return nil
}

func mapError(err error) *httpx.Error {
	if problem, ok := errors.AsType[*format.Error](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, problem.Error())
	}
	switch {
	case errors.Is(err, usecase.ErrUnsupported):
		return httpx.NewError(http.StatusBadRequest, usecase.ErrUnsupported.Error())
	case errors.Is(err, usecase.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, usecase.ErrNotFound.Error())
	case errors.Is(err, usecase.ErrBusy):
		return httpx.NewError(http.StatusTooManyRequests, usecase.ErrBusy.Error())
	}
	return nil
}
