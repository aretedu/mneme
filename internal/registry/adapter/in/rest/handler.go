package rest

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/registry/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

const defaultPageSize = 20

type Handler struct {
	registry usecase.Registry
}

func NewHandler(registry usecase.Registry) *Handler {
	return &Handler{registry: registry}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/registry/decks", handle(h.browse))
	mux.Handle("GET /api/registry/decks/{id}", handle(h.public))
	mux.Handle("POST /api/registry/decks/{id}/copy", handle(h.copyPublic))
	mux.Handle("GET /api/registry/decks/{id}/cards/{card}/image", handle(h.publicImage))
	mux.Handle("GET /api/registry/shared/{token}", handle(h.shared))
	mux.Handle("POST /api/registry/shared/{token}/copy", handle(h.copyShared))
	mux.Handle("GET /api/registry/shared/{token}/cards/{card}/image", handle(h.sharedImage))
	mux.Handle("GET /api/registry/authors", handle(h.authors))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type authorResponse struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	AvatarURL   string    `json:"avatarUrl"`
}

type originResponse struct {
	DeckID uuid.UUID       `json:"deckId"`
	Author *authorResponse `json:"author"`
}

type summaryResponse struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Access      string          `json:"access"`
	Author      *authorResponse `json:"author"`
	Origin      *originResponse `json:"origin"`
	Cards       int             `json:"cards"`
	Copies      int             `json:"copies"`
	PublishedAt *time.Time      `json:"publishedAt"`
}

type imageResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type cardResponse struct {
	ID      uuid.UUID        `json:"id"`
	Title   string           `json:"title"`
	Content string           `json:"content"`
	Front   content.Document `json:"front"`
	Back    content.Document `json:"back"`
	Image   *imageResponse   `json:"image"`
}

type detailResponse struct {
	summaryResponse

	CardList  []cardResponse `json:"cardList"`
	Truncated bool           `json:"truncated"`
}

type browseResponse struct {
	Decks []summaryResponse `json:"decks"`
}

type copiedResponse struct {
	DeckID uuid.UUID `json:"deckId"`
	Cards  int       `json:"cards"`
}

func (h *Handler) browse(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	q := r.URL.Query()

	limit, err := intParam(q, "limit", defaultPageSize)
	if err != nil {
		return err
	}

	offset, err := intParam(q, "offset", 0)
	if err != nil {
		return err
	}

	summaries, err := h.registry.Browse(r.Context(), q.Get("q"), limit, offset)
	if err != nil {
		return err
	}

	out := make([]summaryResponse, 0, len(summaries))
	for _, s := range summaries {
		out = append(out, toSummary(s))
	}

	return httpx.WriteJSON(w, http.StatusOK, browseResponse{Decks: out})
}

func (h *Handler) public(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return usecase.ErrNotFound
	}

	detail, err := h.registry.Public(r.Context(), id)
	if err != nil {
		return err
	}

	base := "/api/registry/decks/" + id.String()

	return httpx.WriteJSON(w, http.StatusOK, toDetail(detail, base))
}

func (h *Handler) shared(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	token := r.PathValue("token")

	detail, err := h.registry.Shared(r.Context(), token)
	if err != nil {
		return err
	}

	base := "/api/registry/shared/" + url.PathEscape(token)

	return httpx.WriteJSON(w, http.StatusOK, toDetail(detail, base))
}

func (h *Handler) copyPublic(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return usecase.ErrNotFound
	}

	copied, err := h.registry.CopyPublic(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, copiedResponse{DeckID: copied.DeckID, Cards: copied.Cards})
}

func (h *Handler) copyShared(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	copied, err := h.registry.CopyShared(r.Context(), userID, r.PathValue("token"))
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, copiedResponse{DeckID: copied.DeckID, Cards: copied.Cards})
}

func (h *Handler) publicImage(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	deckID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return usecase.ErrNotFound
	}

	cardID, ok := httpx.PathUUID(r, "card")
	if !ok {
		return usecase.ErrImageNotFound
	}

	body, info, err := h.registry.PublicImage(r.Context(), deckID, cardID)
	if err != nil {
		return err
	}

	defer func() { _ = body.Close() }()
	serveImage(w, body, info)

	return nil
}

func (h *Handler) sharedImage(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	cardID, ok := httpx.PathUUID(r, "card")
	if !ok {
		return usecase.ErrImageNotFound
	}

	body, info, err := h.registry.SharedImage(r.Context(), r.PathValue("token"), cardID)
	if err != nil {
		return err
	}

	defer func() { _ = body.Close() }()
	serveImage(w, body, info)

	return nil
}

type authorsResponse struct {
	Authors []authorResponse `json:"authors"`
}

func (h *Handler) authors(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	raw := r.URL.Query()["id"]
	if len(raw) > usecase.MaxAuthorIDs {
		return httpx.NewError(http.StatusBadRequest, "too many ids")
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, value := range raw {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil() {
			return httpx.NewError(http.StatusBadRequest, "invalid id")
		}

		ids = append(ids, id)
	}

	authors, err := h.registry.Authors(r.Context(), ids)
	if err != nil {
		return err
	}

	out := make([]authorResponse, 0, len(authors))
	for _, a := range authors {
		out = append(out, *toAuthor(&a))
	}

	return httpx.WriteJSON(w, http.StatusOK, authorsResponse{Authors: out})
}

func serveImage(w http.ResponseWriter, body io.Reader, info usecase.ImageInfo) {
	h := w.Header()
	h.Set("Content-Type", info.ContentType)
	h.Set("Content-Length", strconv.FormatInt(info.Size, 10))
	h.Set("Cache-Control", "private, max-age=86400")
	h.Set("Content-Disposition", "inline")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, io.LimitReader(body, info.Size))
}

func intParam(q url.Values, name string, fallback int) (int, error) {
	raw := q.Get(name)
	if raw == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, httpx.NewError(http.StatusBadRequest, name+" must be a number")
	}

	return n, nil
}

func toAuthor(a *usecase.Author) *authorResponse {
	if a == nil {
		return nil
	}

	return &authorResponse{ID: a.ID, DisplayName: a.DisplayName, AvatarURL: a.AvatarURL}
}

func toSummary(s usecase.Summary) summaryResponse {
	out := summaryResponse{
		ID:          s.Deck.ID,
		Name:        s.Deck.Name,
		Description: s.Deck.Description,
		Access:      string(s.Access),
		Author:      toAuthor(s.Author),
		Cards:       s.Cards,
		Copies:      s.Deck.Copies,
		PublishedAt: s.Deck.PublishedAt,
	}
	if s.Deck.Origin != nil {
		out.Origin = &originResponse{DeckID: s.Deck.Origin.DeckID, Author: toAuthor(s.OriginAuthor)}
	}

	return out
}

func toDetail(d usecase.Detail, base string) detailResponse {
	cards := make([]cardResponse, 0, len(d.Cards))
	for _, c := range d.Cards {
		card := cardResponse{ID: c.ID, Title: c.Title, Content: c.Content, Front: c.Front, Back: c.Back}
		if c.Image != nil {
			card.Image = &imageResponse{
				URL:    base + "/cards/" + c.ID.String() + "/image?v=" + c.Image.ID.String(),
				Width:  c.Image.Width,
				Height: c.Image.Height,
			}
		}

		cards = append(cards, card)
	}

	return detailResponse{summaryResponse: toSummary(d.Summary), CardList: cards, Truncated: d.Truncated}
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, usecase.ErrNotFound.Error())
	case errors.Is(err, usecase.ErrImageNotFound):
		return httpx.NewError(http.StatusNotFound, usecase.ErrImageNotFound.Error())
	case errors.Is(err, usecase.ErrStorageFull):
		return httpx.NewError(http.StatusInsufficientStorage, usecase.ErrStorageFull.Error())
	}

	if validation, ok := errors.AsType[*usecase.ValidationError](err); ok {
		return httpx.NewError(http.StatusBadRequest, validation.Message)
	}

	return nil
}
