package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/aretedu/mneme-admin/internal/console/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

const maxBodyBytes = 16 << 10

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Handler struct {
	service *usecase.Service
	encode  protojson.MarshalOptions
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service, encode: protojson.MarshalOptions{EmitUnpopulated: true}}
}

func (h *Handler) Routes(mux Router) {
	routes := map[string]httpx.HandlerFunc{
		"GET /api/admin/users":                        h.users,
		"GET /api/admin/users/{id}":                   h.overview,
		"GET /api/admin/users/{id}/tokens":            h.tokens,
		"GET /api/admin/users/{id}/ai":                h.ai,
		"GET /api/admin/users/{id}/events":            h.events,
		"GET /api/admin/users/{id}/library":           h.library,
		"GET /api/admin/users/{id}/decks/{deck}":      h.deck,
		"GET /api/admin/users/{id}/reviews":           h.reviews,
		"GET /api/admin/users/{id}/files":             h.files,
		"GET /api/admin/users/{id}/billing":           h.billing,
		"GET /api/admin/users/{id}/chat":              h.chat,
		"GET /api/admin/users/{id}/journal":           h.journal,
		"POST /api/admin/users/{id}/actions/{action}": h.act,
	}

	for pattern, fn := range routes {
		mux.Handle(pattern, auth.RequireAdmin(httpx.Handle(fn, mapError)))
	}
}

func mapError(err error) *httpx.Error {
	if statusErr, ok := errors.AsType[*usecase.StatusError](err); ok {
		return httpx.NewError(http.StatusConflict, statusErr.Message)
	}

	switch {
	case errors.Is(err, usecase.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, err.Error())
	case errors.Is(err, usecase.ErrInvalid):
		return httpx.NewError(http.StatusBadRequest, err.Error())
	case errors.Is(err, usecase.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, err.Error())
	}

	return nil
}

func adminID(r *http.Request) (uuid.UUID, error) {
	id, ok := auth.UserID(r.Context())
	if !ok {
		return uuid.UUID{}, httpx.NewError(http.StatusUnauthorized, "unauthorized")
	}

	return id, nil
}

func target(r *http.Request) (uuid.UUID, uuid.UUID, error) {
	admin, err := adminID(r)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}

	user, ok := httpx.PathUUID(r, "id")
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, httpx.NewError(http.StatusBadRequest, "user id must be a uuid")
	}

	return admin, user, nil
}

func queryInt(r *http.Request, name string) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, httpx.NewError(http.StatusBadRequest, name+" must be a non-negative integer")
	}

	return n, nil
}

func queryTime(r *http.Request, name string) (time.Time, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return time.Time{}, nil
	}

	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, httpx.NewError(http.StatusBadRequest, name+" must be an RFC 3339 time")
	}

	return t, nil
}

func queryList(r *http.Request, name string) []string {
	var out []string

	for item := range strings.SplitSeq(r.URL.Query().Get(name), ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}

	return out
}

func cursor(r *http.Request) (usecase.Cursor, error) {
	before, err := queryTime(r, "before")
	if err != nil {
		return usecase.Cursor{}, err
	}

	limit, err := queryInt(r, "limit")
	if err != nil {
		return usecase.Cursor{}, err
	}

	return usecase.Cursor{Before: before, Limit: limit}, nil
}

func page(r *http.Request) (usecase.Page, error) {
	limit, err := queryInt(r, "limit")
	if err != nil {
		return usecase.Page{}, err
	}

	offset, err := queryInt(r, "offset")
	if err != nil {
		return usecase.Page{}, err
	}

	return usecase.Page{Query: strings.TrimSpace(r.URL.Query().Get("q")), Limit: limit, Offset: offset}, nil
}

func (h *Handler) message(msg proto.Message) (json.RawMessage, error) {
	if msg == nil {
		return json.RawMessage("null"), nil
	}

	raw, err := h.encode.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("encode %T: %w", msg, err)
	}

	return raw, nil
}

func (h *Handler) result(w http.ResponseWriter, res usecase.Result) error {
	body := map[string]any{"unavailable": nonNil(res.Unavailable)}

	for _, part := range res.Parts {
		raw, err := h.message(part.Message)
		if err != nil {
			return err
		}

		body[part.Name] = raw
	}

	return httpx.WriteJSON(w, http.StatusOK, body)
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}

	return list
}

func (h *Handler) users(w http.ResponseWriter, r *http.Request) error {
	admin, err := adminID(r)
	if err != nil {
		return err
	}

	p, err := page(r)
	if err != nil {
		return err
	}

	res, err := h.service.Users(r.Context(), admin, p)
	if err != nil {
		return err
	}

	return h.result(w, res)
}

func (h *Handler) section(
	fn func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error),
) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		admin, user, err := target(r)
		if err != nil {
			return err
		}

		res, err := fn(r, admin, user)
		if err != nil {
			return err
		}

		return h.result(w, res)
	}
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		return h.service.Overview(r.Context(), admin, user)
	})(w, r)
}

func (h *Handler) tokens(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		return h.service.Tokens(r.Context(), admin, user)
	})(w, r)
}

func (h *Handler) ai(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		days, err := queryInt(r, "days")
		if err != nil {
			return usecase.Result{}, err
		}

		c, err := cursor(r)
		if err != nil {
			return usecase.Result{}, err
		}

		return h.service.AI(r.Context(), admin, user, days, c)
	})(w, r)
}

func (h *Handler) library(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		return h.service.Library(r.Context(), admin, user)
	})(w, r)
}

func (h *Handler) deck(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		deck, ok := httpx.PathUUID(r, "deck")
		if !ok {
			return usecase.Result{}, httpx.NewError(http.StatusBadRequest, "deck id must be a uuid")
		}

		return h.service.Deck(r.Context(), admin, user, deck)
	})(w, r)
}

func (h *Handler) reviews(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		c, err := cursor(r)
		if err != nil {
			return usecase.Result{}, err
		}

		return h.service.Reviews(r.Context(), admin, user, c)
	})(w, r)
}

func (h *Handler) files(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		p, err := page(r)
		if err != nil {
			return usecase.Result{}, err
		}

		return h.service.Files(r.Context(), admin, user, p)
	})(w, r)
}

func (h *Handler) billing(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		return h.service.Billing(r.Context(), admin, user)
	})(w, r)
}

func (h *Handler) chat(w http.ResponseWriter, r *http.Request) error {
	return h.section(func(r *http.Request, admin, user uuid.UUID) (usecase.Result, error) {
		var conversation *uuid.UUID

		if raw := r.URL.Query().Get("conversation"); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				return usecase.Result{}, httpx.NewError(http.StatusBadRequest, "conversation must be a uuid")
			}

			conversation = &id
		}

		c, err := cursor(r)
		if err != nil {
			return usecase.Result{}, err
		}

		return h.service.Chat(r.Context(), admin, user, conversation, c)
	})(w, r)
}

type eventsBody struct {
	Events      []json.RawMessage `json:"events"`
	Unavailable []string          `json:"unavailable"`
	Next        *nextCursor       `json:"next"`
}

type nextCursor struct {
	Before   time.Time `json:"before"`
	BeforeID string    `json:"beforeId"`
}

func (h *Handler) events(w http.ResponseWriter, r *http.Request) error {
	admin, user, err := target(r)
	if err != nil {
		return err
	}

	c, err := cursor(r)
	if err != nil {
		return err
	}

	res, err := h.service.Events(r.Context(), admin, user, usecase.EventQuery{
		Before: c.Before, BeforeID: r.URL.Query().Get("beforeId"), Services: queryList(r, "service"),
		Kinds: queryList(r, "kind"), Limit: c.Limit,
	})
	if err != nil {
		return err
	}

	body := eventsBody{Events: make([]json.RawMessage, 0, len(res.Events)), Unavailable: nonNil(res.Unavailable)}

	for _, event := range res.Events {
		raw, err := h.message(event)
		if err != nil {
			return err
		}

		body.Events = append(body.Events, raw)
	}

	if res.Next != nil {
		body.Next = &nextCursor{Before: res.Next.Before, BeforeID: res.Next.BeforeID}
	}

	return httpx.WriteJSON(w, http.StatusOK, body)
}

type journalAction struct {
	ID         uuid.UUID      `json:"id"`
	AdminID    uuid.UUID      `json:"adminId"`
	TargetName string         `json:"targetName"`
	Action     string         `json:"action"`
	Reason     string         `json:"reason"`
	Payload    map[string]any `json:"payload"`
	Outcome    string         `json:"outcome"`
	Error      string         `json:"error"`
	At         time.Time      `json:"at"`
	FinishedAt *time.Time     `json:"finishedAt"`
}

type journalView struct {
	AdminID uuid.UUID `json:"adminId"`
	Section string    `json:"section"`
	At      time.Time `json:"at"`
}

type journalBody struct {
	Actions []journalAction `json:"actions"`
	Views   []journalView   `json:"views"`
}

func (h *Handler) journal(w http.ResponseWriter, r *http.Request) error {
	_, user, err := target(r)
	if err != nil {
		return err
	}

	log, err := h.service.Log(r.Context(), user)
	if err != nil {
		return err
	}

	body := journalBody{
		Actions: make([]journalAction, 0, len(log.Actions)), Views: make([]journalView, 0, len(log.Views)),
	}

	for _, a := range log.Actions {
		body.Actions = append(body.Actions, journalAction{
			ID: a.ID, AdminID: a.AdminID, TargetName: a.TargetName, Action: a.Action, Reason: a.Reason,
			Payload: a.Payload, Outcome: a.Outcome, Error: a.Error, At: a.At, FinishedAt: a.FinishedAt,
		})
	}

	for _, v := range log.Views {
		body.Views = append(body.Views, journalView{AdminID: v.AdminID, Section: v.Section, At: v.At})
	}

	return httpx.WriteJSON(w, http.StatusOK, body)
}

type actionRequest struct {
	Reason     string    `json:"reason"`
	Confirm    string    `json:"confirm"`
	SessionID  string    `json:"sessionId"`
	TokenID    string    `json:"tokenId"`
	DeckID     string    `json:"deckId"`
	FileID     string    `json:"fileId"`
	Plan       string    `json:"plan"`
	Until      time.Time `json:"until"`
	QuotaBytes int64     `json:"quotaBytes"`
	ClearQuota bool      `json:"clearQuota"`
}

type actionBody struct {
	JournalID uuid.UUID       `json:"journalId"`
	Result    json.RawMessage `json:"result"`
}

func (h *Handler) act(w http.ResponseWriter, r *http.Request) error {
	admin, user, err := target(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[actionRequest](w, r, maxBodyBytes)
	if err != nil {
		return err
	}

	res, err := h.service.Act(r.Context(), admin, user, usecase.ActionInput{
		Action: usecase.Action(r.PathValue("action")), Reason: req.Reason, Confirm: req.Confirm,
		SessionID: req.SessionID, TokenID: req.TokenID, DeckID: req.DeckID, FileID: req.FileID, Plan: req.Plan,
		Until: req.Until, QuotaBytes: req.QuotaBytes, ClearQuota: req.ClearQuota,
	})
	if err != nil {
		return err
	}

	raw, err := h.message(res.Response)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, actionBody{JournalID: res.JournalID, Result: raw})
}
