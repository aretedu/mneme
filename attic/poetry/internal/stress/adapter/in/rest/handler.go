package rest

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-poetry/internal/stress/domain"
	"github.com/aretedu/mneme-poetry/internal/stress/usecase"
)

type Stress interface {
	Status(ctx context.Context) (usecase.Status, error)
	Lookup(ctx context.Context, words []string) (map[string][][]int, error)
	Analyze(ctx context.Context, language, text string) (domain.Analysis, error)
}

type Handler struct {
	stress       Stress
	maxBodyBytes int64
}

func NewHandler(stress Stress, maxBodyBytes int64) *Handler {
	return &Handler{stress: stress, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/poetry/stress/status", handle(h.status))
	mux.Handle("POST /api/poetry/stress/analyze", handle(h.analyze))
	mux.Handle("POST /api/poetry/stress/lookup", handle(h.lookup))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type statusResponse struct {
	Ready    bool       `json:"ready"`
	Words    int        `json:"words"`
	LoadedAt *time.Time `json:"loadedAt"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	st, err := h.stress.Status(r.Context())
	if err != nil {
		return err
	}

	out := statusResponse{Ready: st.Ready, Words: st.Words}
	if !st.LoadedAt.IsZero() {
		out.LoadedAt = &st.LoadedAt
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type analyzeRequest struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

type findingResponse struct {
	Line    int      `json:"line"`
	Start   int      `json:"start"`
	End     int      `json:"end"`
	Word    string   `json:"word"`
	Options []string `json:"options"`
	Status  string   `json:"status"`
}

type analyzeResponse struct {
	Text     string            `json:"text"`
	Findings []findingResponse `json:"findings"`
}

func (h *Handler) analyze(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[analyzeRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	if req.Language != "uk" && req.Language != "en" {
		return &domain.ValidationError{Message: "language must be uk or en"}
	}

	if len([]rune(req.Text)) > 20000 {
		return &domain.ValidationError{Message: "the text is too long"}
	}

	analysis, err := h.stress.Analyze(r.Context(), req.Language, req.Text)
	if err != nil {
		return err
	}

	out := analyzeResponse{Text: analysis.Text, Findings: make([]findingResponse, 0, len(analysis.Findings))}
	for _, f := range analysis.Findings {
		options := f.Options
		if options == nil {
			options = []string{}
		}

		out.Findings = append(out.Findings, findingResponse{
			Line: f.Line, Start: f.Start, End: f.End, Word: f.Word, Options: options, Status: string(f.Status),
		})
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type lookupRequest struct {
	Words []string `json:"words"`
}

func (h *Handler) lookup(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[lookupRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	if len(req.Words) > domain.MaxLookupWords {
		return &domain.ValidationError{Message: "too many words: at most 500"}
	}

	keys := make([]string, 0, len(req.Words))
	for _, word := range req.Words {
		if key := domain.LookupKey(word); key != "" {
			keys = append(keys, key)
		}
	}

	found, err := h.stress.Lookup(r.Context(), keys)
	if err != nil {
		return err
	}

	out := make(map[string][][]int, len(found))
	for word, variants := range found {
		out[word] = variants
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"words": out})
}

func mapError(err error) *httpx.Error {
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	return nil
}
