package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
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
	mux.Handle("GET /api/decks/{id}/document", handle(h.document))
	mux.Handle("POST /api/decks/{id}/document/plan", handle(h.planDocument))
	mux.Handle("PUT /api/decks/{id}/document", handle(h.applyDocument))
	mux.Handle("POST /api/decks/{id}/split", handle(h.split))
}

const maxSplitBody = 1024

type splitRequest struct {
	Size int `json:"size"`
}

type splitDeck struct {
	ID       uuid.UUID  `json:"id"`
	Name     string     `json:"name"`
	FolderID *uuid.UUID `json:"folderId"`
}

type splitResponse struct {
	Decks []splitDeck `json:"decks"`
}

func (h *Handler) split(w http.ResponseWriter, r *http.Request) error {
	userID, deckID, err := deckRequest(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[splitRequest](w, r, maxSplitBody)
	if err != nil {
		return err
	}

	decks, err := h.transfer.Split(r.Context(), userID, deckID, req.Size)
	if err != nil {
		return err
	}

	out := splitResponse{Decks: make([]splitDeck, 0, len(decks))}
	for _, deck := range decks {
		out.Decks = append(out.Decks, splitDeck{ID: deck.ID, Name: deck.Name, FolderID: deck.FolderID})
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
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

	var opts usecase.ImportOptions
	if opts.DeckID, err = optionalID(q.Get("deckId"), "invalid deck id"); err != nil {
		return err
	}

	if opts.FolderID, err = optionalID(q.Get("folderId"), "invalid folder id"); err != nil {
		return err
	}

	opts.Name = q.Get("name")

	raw, err := h.readDocument(w, r)
	if err != nil {
		return err
	}

	if len(raw) == 0 {
		return httpx.NewError(http.StatusBadRequest, "the file is empty")
	}

	imported, err := h.transfer.Import(r.Context(), userID, raw, opts)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, importedResponse{
		DeckID: imported.DeckID, Cards: imported.Cards, Created: imported.Created,
	})
}

func optionalID(raw, message string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}

	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return nil, httpx.NewError(http.StatusBadRequest, message)
	}

	return &id, nil
}

func (h *Handler) exportDeck(w http.ResponseWriter, r *http.Request) error {
	userID, deckID, err := deckRequest(r)
	if err != nil {
		return err
	}

	export, err := h.transfer.Export(r.Context(), userID, deckID)
	if err != nil {
		return err
	}

	header := w.Header()
	header.Set("Content-Type", export.ContentType)
	header.Set("Content-Disposition", mime.FormatMediaType("attachment",
		map[string]string{"filename": export.Filename}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	if err := export.Write(w); err != nil {
		slog.WarnContext(r.Context(), "export interrupted", "deck_id", deckID.String(), "err", err)
	}

	return nil
}

type planCard struct {
	ID       uuid.UUID `json:"id"`
	Question string    `json:"question"`
}

type planResponse struct {
	Renamed            bool       `json:"renamed"`
	DescriptionChanged bool       `json:"descriptionChanged"`
	Created            int        `json:"created"`
	Updated            int        `json:"updated"`
	Deleted            []planCard `json:"deleted"`
	ImagesRemoved      int        `json:"imagesRemoved"`
	ImagesAdded        int        `json:"imagesAdded"`
	Unchanged          int        `json:"unchanged"`
}

type appliedResponse struct {
	Plan     planResponse    `json:"plan"`
	Document json.RawMessage `json:"document"`
	Version  string          `json:"version"`
}

func toPlan(p usecase.Plan) planResponse {
	deleted := make([]planCard, 0, len(p.Deleted))
	for _, card := range p.Deleted {
		deleted = append(deleted, planCard{ID: card.ID, Question: card.Question})
	}

	return planResponse{
		Renamed:            p.Renamed,
		DescriptionChanged: p.DescriptionChanged,
		Created:            p.Created,
		Updated:            p.Updated,
		Deleted:            deleted,
		ImagesRemoved:      p.ImagesRemoved,
		ImagesAdded:        p.ImagesAdded,
		Unchanged:          p.Unchanged,
	}
}

func (h *Handler) document(w http.ResponseWriter, r *http.Request) error {
	userID, deckID, err := deckRequest(r)
	if err != nil {
		return err
	}

	doc, err := h.transfer.Document(r.Context(), userID, deckID)
	if err != nil {
		return err
	}

	header := w.Header()
	header.Set("Content-Type", "application/json")
	header.Set("ETag", doc.Version)
	header.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(doc.Body)

	return err
}

func (h *Handler) planDocument(w http.ResponseWriter, r *http.Request) error {
	userID, deckID, err := deckRequest(r)
	if err != nil {
		return err
	}

	raw, err := h.readDocument(w, r)
	if err != nil {
		return err
	}

	plan, err := h.transfer.PlanDocument(r.Context(), userID, deckID, raw, r.Header.Get("If-Match"))
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toPlan(plan))
}

func (h *Handler) applyDocument(w http.ResponseWriter, r *http.Request) error {
	userID, deckID, err := deckRequest(r)
	if err != nil {
		return err
	}

	raw, err := h.readDocument(w, r)
	if err != nil {
		return err
	}

	plan, doc, err := h.transfer.ApplyDocument(r.Context(), userID, deckID, raw, r.Header.Get("If-Match"))
	if err != nil {
		return err
	}

	w.Header().Set("ETag", doc.Version)

	return httpx.WriteJSON(w, http.StatusOK, appliedResponse{
		Plan: toPlan(plan), Document: doc.Body, Version: doc.Version,
	})
}

func deckRequest(r *http.Request) (uuid.UUID, uuid.UUID, error) {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}

	deckID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, usecase.ErrNotFound
	}

	return userID, deckID, nil
}

func (h *Handler) readDocument(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return nil, httpx.NewError(http.StatusUnsupportedMediaType, "the document must be sent as application/json")
	}

	limit := h.limits.MaxTextBytes
	if r.ContentLength > limit {
		return nil, httpx.NewError(http.StatusRequestEntityTooLarge, "the document is too large")
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if maxErr, ok := errors.AsType[*http.MaxBytesError](err); ok && maxErr != nil {
		return nil, httpx.NewError(http.StatusRequestEntityTooLarge, "the document is too large")
	}

	if err != nil {
		return nil, httpx.NewError(http.StatusBadRequest, "the upload was interrupted")
	}

	return raw, nil
}

func mapError(err error) *httpx.Error {
	if problem, ok := errors.AsType[*format.Error](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, problem.Error())
	}

	if problem, ok := errors.AsType[*usecase.SplitError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, problem.Message)
	}

	switch {
	case errors.Is(err, usecase.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, usecase.ErrNotFound.Error())
	case errors.Is(err, usecase.ErrStale):
		return httpx.NewError(http.StatusPreconditionFailed, usecase.ErrStale.Error())
	case errors.Is(err, usecase.ErrNoVersion):
		return httpx.NewError(http.StatusPreconditionRequired, usecase.ErrNoVersion.Error())
	case errors.Is(err, usecase.ErrBusy):
		return httpx.NewError(http.StatusTooManyRequests, usecase.ErrBusy.Error())
	case errors.Is(err, usecase.ErrStorageFull):
		return httpx.NewError(http.StatusInsufficientStorage, usecase.ErrStorageFull.Error())
	}

	return nil
}
