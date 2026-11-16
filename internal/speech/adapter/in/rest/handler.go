package rest

import (
	"errors"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	speech       usecase.Speaker
	defaults     func(language string) string
	maxBodyBytes int64
}

func NewHandler(speech usecase.Speaker, defaults func(string) string, maxBodyBytes int64) *Handler {
	return &Handler{speech: speech, defaults: defaults, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/audio/voices", handle(h.voices))
	mux.Handle("GET /api/audio/characters", handle(h.listCharacters))
	mux.Handle("POST /api/audio/characters", handle(h.createCharacter))
	mux.Handle("PUT /api/audio/characters/{id}", handle(h.updateCharacter))
	mux.Handle("DELETE /api/audio/characters/{id}", handle(h.deleteCharacter))
	mux.Handle("PUT /api/audio/characters/{id}/public", handle(h.publishCharacter))
	mux.Handle("GET /api/audio/registry/characters", handle(h.browseCharacters))
	mux.Handle("POST /api/audio/registry/characters/{id}/copy", handle(h.copyCharacter))
	mux.Handle("POST /api/audio/speech", handle(h.speak))
	mux.Handle("POST /api/audio/preview", handle(h.preview))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type voiceResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Language    string `json:"language"`
	Gender      string `json:"gender"`
	License     string `json:"license"`
	Attribution string `json:"attribution,omitempty"`
	Source      string `json:"source"`
}

type voicesResponse struct {
	Voices   []voiceResponse   `json:"voices"`
	Defaults map[string]string `json:"defaults"`
}

type characterRequest struct {
	Name   string             `json:"name"`
	Voice  string             `json:"voice"`
	Params domain.ParamsPatch `json:"params"`
}

type characterResponse struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Voice       string          `json:"voice"`
	Params      domain.Params   `json:"params"`
	Public      bool            `json:"public"`
	PublishedAt *time.Time      `json:"publishedAt"`
	Copies      int             `json:"copies"`
	Origin      *originResponse `json:"origin"`
	AuthorID    *uuid.UUID      `json:"authorId,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

type originResponse struct {
	CharacterID uuid.UUID `json:"characterId"`
	AuthorID    uuid.UUID `json:"authorId"`
}

type speechRequest struct {
	Text    string             `json:"text"`
	Voice   string             `json:"voice"`
	Params  domain.ParamsPatch `json:"params"`
	Subject string             `json:"subject"`
}

type clipResponse struct {
	ID         uuid.UUID `json:"id"`
	FileID     uuid.UUID `json:"fileId"`
	URL        string    `json:"url"`
	Voice      string    `json:"voice"`
	Text       string    `json:"text"`
	DurationMs int64     `json:"durationMs"`
	Size       int64     `json:"size"`
}

type speechResponse struct {
	Clip   clipResponse `json:"clip"`
	Cached bool         `json:"cached"`
}

func (h *Handler) voices(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}
	out := voicesResponse{Defaults: map[string]string{}}
	for _, v := range h.speech.Voices() {
		out.Voices = append(out.Voices, voiceResponse{ID: v.ID, Name: v.Name, Language: v.Language, Gender: v.Gender, License: v.License, Attribution: v.Attribution, Source: v.Source})
		if _, ok := out.Defaults[v.Language]; !ok {
			out.Defaults[v.Language] = h.defaults(v.Language)
		}
	}
	if out.Voices == nil {
		out.Voices = []voiceResponse{}
	}
	return httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) listCharacters(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	list, err := h.speech.ListCharacters(r.Context(), userID)
	if err != nil {
		return err
	}
	out := make([]characterResponse, 0, len(list))
	for _, c := range list {
		out = append(out, toCharacter(c))
	}
	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"characters": out})
}

func (h *Handler) createCharacter(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	req, err := httpx.DecodeJSON[characterRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}
	c, err := h.speech.CreateCharacter(r.Context(), userID, usecase.CharacterInput{Name: req.Name, VoiceID: req.Voice, Params: domain.DefaultParams().With(req.Params)})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusCreated, toCharacter(c))
}

func (h *Handler) updateCharacter(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}
	req, err := httpx.DecodeJSON[characterRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}
	c, err := h.speech.UpdateCharacter(r.Context(), userID, id, usecase.CharacterInput{Name: req.Name, VoiceID: req.Voice, Params: domain.DefaultParams().With(req.Params)})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, toCharacter(c))
}

func (h *Handler) deleteCharacter(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}
	if err := h.speech.DeleteCharacter(r.Context(), userID, id); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

func (h *Handler) speak(w http.ResponseWriter, r *http.Request) error {
	userID, req, err := h.speechRequest(w, r)
	if err != nil {
		return err
	}
	speech, err := h.speech.Speak(r.Context(), userID, req)
	if err != nil {
		return err
	}
	c := speech.Clip
	return httpx.WriteJSON(w, http.StatusOK, speechResponse{
		Cached: speech.Cached,
		Clip: clipResponse{
			ID:         c.ID,
			FileID:     c.FileID,
			URL:        "/api/drive/files/" + c.FileID.String() + "/content",
			Voice:      c.VoiceID,
			Text:       c.Text,
			DurationMs: c.DurationMs,
			Size:       c.Size,
		},
	})
}

func (h *Handler) preview(w http.ResponseWriter, r *http.Request) error {
	userID, req, err := h.speechRequest(w, r)
	if err != nil {
		return err
	}
	data, err := h.speech.Preview(r.Context(), userID, req)
	if err != nil {
		return err
	}
	header := w.Header()
	header.Set("Content-Type", "audio/ogg")
	header.Set("Content-Length", strconv.Itoa(len(data)))
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	return err
}

func (h *Handler) speechRequest(w http.ResponseWriter, r *http.Request) (uuid.UUID, usecase.SpeechRequest, error) {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return uuid.UUID{}, usecase.SpeechRequest{}, err
	}
	body, err := httpx.DecodeJSON[speechRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return uuid.UUID{}, usecase.SpeechRequest{}, err
	}
	ref, err := domain.ParseVoiceRef(body.Voice)
	if err != nil {
		return uuid.UUID{}, usecase.SpeechRequest{}, err
	}
	return userID, usecase.SpeechRequest{Text: body.Text, Voice: ref, Params: body.Params, Subject: body.Subject}, nil
}

func toCharacter(c domain.Character) characterResponse {
	out := characterResponse{ID: c.ID, Name: c.Name, Voice: c.VoiceID, Params: c.Params, Public: c.Public(), PublishedAt: c.PublishedAt, Copies: c.Copies, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
	if c.Origin != nil {
		out.Origin = &originResponse{CharacterID: c.Origin.CharacterID, AuthorID: c.Origin.AuthorID}
	}
	return out
}

func (h *Handler) publishCharacter(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}
	req, err := httpx.DecodeJSON[struct {
		Public bool `json:"public"`
	}](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}
	c, err := h.speech.PublishCharacter(r.Context(), userID, id, req.Public)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, toCharacter(c))
}

func (h *Handler) browseCharacters(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit == 0 {
		limit = 20
	}
	list, err := h.speech.BrowseCharacters(r.Context(), q.Get("q"), limit, offset)
	if err != nil {
		return err
	}
	out := make([]characterResponse, 0, len(list))
	for _, c := range list {
		item := toCharacter(c)
		owner := c.OwnerID
		item.AuthorID = &owner
		out = append(out, item)
	}
	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"characters": out})
}

func (h *Handler) copyCharacter(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}
	c, err := h.speech.CopyCharacter(r.Context(), userID, id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusCreated, toCharacter(c))
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrStorageFull):
		return httpx.NewError(http.StatusInsufficientStorage, domain.ErrStorageFull.Error())
	case errors.Is(err, domain.ErrBusy):
		return httpx.NewError(http.StatusTooManyRequests, domain.ErrBusy.Error())
	case errors.Is(err, domain.ErrTooLong):
		return httpx.NewError(http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrNothingToSay):
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrNothingToSay.Error())
	case errors.Is(err, domain.ErrVoiceMissing):
		return httpx.NewError(http.StatusUnprocessableEntity, err.Error())
	}
	if v, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, v.Message)
	}
	return nil
}
