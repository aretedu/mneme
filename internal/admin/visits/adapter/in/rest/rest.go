package rest

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/admin/visits/domain"
	"github.com/aretedu/mneme/internal/admin/visits/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

const (
	maxBeaconBytes = 2 << 10
	timezoneHeader = "X-Timezone"
)

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Options struct {
	CookieName     string
	CookieMaxAge   time.Duration
	CookieSecure   bool
	ClientIPHeader string
	CountryHeader  string
	RateLimit      int
	RateWindow     time.Duration
}

type Handler struct {
	service *usecase.Service
	opts    Options
	limiter *limiter
}

func NewHandler(service *usecase.Service, opts Options, now func() time.Time) *Handler {
	return &Handler{service: service, opts: opts, limiter: newLimiter(opts.RateLimit, opts.RateWindow, now)}
}

func (h *Handler) PublicRoutes(mux Router) {
	mux.Handle("POST /api/visits", http.HandlerFunc(h.beacon))
}

func (h *Handler) AdminRoutes(mux Router) {
	routes := map[string]httpx.HandlerFunc{
		"GET /api/admin/visits/summary":    h.summary,
		"GET /api/admin/visitors":          h.visitors,
		"GET /api/admin/visitors/{id}":     h.visitor,
		"GET /api/admin/users/{id}/visits": h.userVisits,
	}

	for pattern, fn := range routes {
		mux.Handle(pattern, auth.RequireAdmin(httpx.Handle(fn, mapError)))
	}
}

type beaconRequest struct {
	Path      string `json:"path"`
	Referrer  string `json:"referrer"`
	Automated bool   `json:"automated"`
}

func (h *Handler) beacon(w http.ResponseWriter, r *http.Request) {
	in, err := httpx.DecodeJSON[beaconRequest](w, r, maxBeaconBytes)
	if err != nil {
		httpx.WriteError(w, r, err, nil)
		return
	}

	ip := r.Header.Get(h.opts.ClientIPHeader)
	if !h.limiter.allow(ip) {
		httpx.NoContent(w)
		return
	}

	hit := domain.Hit{
		VisitorID: h.visitorID(r), Path: in.Path, Referrer: in.Referrer, IP: ip,
		Country: r.Header.Get(h.opts.CountryHeader), UserAgent: r.UserAgent(), Automated: in.Automated,
	}
	if id, ok := auth.UserID(r.Context()); ok {
		hit.UserID = &id
	}

	visitorID, fresh := h.service.Record(r.Context(), hit)
	if fresh {
		http.SetCookie(w, &http.Cookie{
			Name: h.opts.CookieName, Value: visitorID.String(), Path: "/", MaxAge: int(h.opts.CookieMaxAge.Seconds()),
			HttpOnly: true, Secure: h.opts.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}

	httpx.NoContent(w)
}

func (h *Handler) visitorID(r *http.Request) uuid.UUID {
	cookie, err := r.Cookie(h.opts.CookieName)
	if err != nil {
		return uuid.Nil()
	}

	id, err := uuid.Parse(cookie.Value)
	if err != nil {
		return uuid.Nil()
	}

	return id
}

type count struct {
	Key string `json:"key"`
	N   int    `json:"n"`
}

type day struct {
	Day      string `json:"day"`
	Visitors int    `json:"visitors"`
	Views    int    `json:"views"`
}

type summaryResponse struct {
	Days      int     `json:"days"`
	Visitors  int     `json:"visitors"`
	Guests    int     `json:"guests"`
	Users     int     `json:"users"`
	Views     int     `json:"views"`
	Bots      int     `json:"bots"`
	Daily     []day   `json:"daily"`
	Paths     []count `json:"paths"`
	Referrers []count `json:"referrers"`
	Countries []count `json:"countries"`
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) error {
	days, err := queryInt(r, "days")
	if err != nil {
		return err
	}

	zone, err := timezone(r)
	if err != nil {
		return err
	}

	s, err := h.service.Summary(r.Context(), days, zone)
	if err != nil {
		return err
	}

	out := summaryResponse{
		Days: usecase.SummaryDays(days), Visitors: s.Visitors, Guests: s.Guests, Users: s.Users, Views: s.Views,
		Bots:  s.Bots,
		Daily: make([]day, 0, len(s.Days)), Paths: counts(s.Paths), Referrers: counts(s.Referrers),
		Countries: counts(s.Countries),
	}

	for _, d := range s.Days {
		out.Daily = append(out.Daily, day{Day: d.Day.Format(time.DateOnly), Visitors: d.Visitors, Views: d.Views})
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type visitorBody struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *uuid.UUID `json:"userId"`
	UserName    string     `json:"userName"`
	FirstSeenAt time.Time  `json:"firstSeenAt"`
	LastSeenAt  time.Time  `json:"lastSeenAt"`
	IP          string     `json:"ip"`
	Country     string     `json:"country"`
	UserAgent   string     `json:"userAgent"`
	Bot         bool       `json:"bot"`
	Views       int        `json:"views"`
}

type viewBody struct {
	ID        uuid.UUID  `json:"id"`
	VisitorID uuid.UUID  `json:"visitorId"`
	UserID    *uuid.UUID `json:"userId"`
	At        time.Time  `json:"at"`
	Path      string     `json:"path"`
	Referrer  string     `json:"referrer"`
	IP        string     `json:"ip"`
	Country   string     `json:"country"`
	UserAgent string     `json:"userAgent"`
	Bot       bool       `json:"bot"`
}

type cursor struct {
	Before   time.Time `json:"before"`
	BeforeID uuid.UUID `json:"beforeId"`
}

type visitorsResponse struct {
	Visitors []visitorBody `json:"visitors"`
	Next     *cursor       `json:"next"`
}

func (h *Handler) visitors(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()

	kind, ok := domain.ParseKind(q.Get("kind"))
	if !ok {
		return httpx.NewError(http.StatusBadRequest, "kind must be guests, users or bots")
	}

	limit, err := queryInt(r, "limit")
	if err != nil {
		return err
	}

	before, err := queryTime(r, "before")
	if err != nil {
		return err
	}

	filter := domain.Filter{
		Kind: kind, IP: strings.TrimSpace(q.Get("ip")), Before: before, Limit: usecase.VisitorLimit(limit),
	}
	if len(filter.IP) > 64 {
		return httpx.NewError(http.StatusBadRequest, "ip filter is too long")
	}

	if !before.IsZero() {
		id, err := uuid.Parse(q.Get("beforeId"))
		if err != nil {
			return httpx.NewError(http.StatusBadRequest, "beforeId must be a uuid")
		}

		filter.BeforeID = id
	}

	page, err := h.service.Visitors(r.Context(), filter)
	if err != nil {
		return err
	}

	out := visitorsResponse{Visitors: make([]visitorBody, 0, len(page.Visitors))}
	for _, v := range page.Visitors {
		out.Visitors = append(out.Visitors, visitorJSON(v, page.Names))
	}

	if n := len(page.Visitors); n > 0 && n == filter.Limit {
		last := page.Visitors[n-1]
		out.Next = &cursor{Before: last.LastSeenAt, BeforeID: last.ID}
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type visitorResponse struct {
	Visitor visitorBody `json:"visitor"`
	Views   []viewBody  `json:"views"`
}

func (h *Handler) visitor(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return httpx.NewError(http.StatusBadRequest, "visitor id must be a uuid")
	}

	before, err := queryTime(r, "before")
	if err != nil {
		return err
	}

	limit, err := queryInt(r, "limit")
	if err != nil {
		return err
	}

	d, err := h.service.Visitor(r.Context(), id, before, limit)
	if err != nil {
		return err
	}

	names := map[uuid.UUID]string{}
	if d.Visitor.UserID != nil {
		names[*d.Visitor.UserID] = d.Name
	}

	return httpx.WriteJSON(w, http.StatusOK, visitorResponse{
		Visitor: visitorJSON(d.Visitor, names), Views: views(d.Views),
	})
}

type userVisitsResponse struct {
	Visitors []visitorBody `json:"visitors"`
	Views    []viewBody    `json:"views"`
}

func (h *Handler) userVisits(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return httpx.NewError(http.StatusBadRequest, "user id must be a uuid")
	}

	before, err := queryTime(r, "before")
	if err != nil {
		return err
	}

	d, err := h.service.UserVisits(r.Context(), id, before, 0)
	if err != nil {
		return err
	}

	out := userVisitsResponse{Visitors: make([]visitorBody, 0, len(d.Visitors)), Views: views(d.Views)}
	for _, v := range d.Visitors {
		out.Visitors = append(out.Visitors, visitorJSON(v, nil))
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

func visitorJSON(v domain.Visitor, names map[uuid.UUID]string) visitorBody {
	out := visitorBody{
		ID: v.ID, UserID: v.UserID, FirstSeenAt: v.FirstSeenAt, LastSeenAt: v.LastSeenAt, IP: v.IP,
		Country: v.Country, UserAgent: v.UserAgent, Bot: v.Bot, Views: v.Views,
	}
	if v.UserID != nil {
		out.UserName = names[*v.UserID]
	}

	return out
}

func views(list []domain.View) []viewBody {
	out := make([]viewBody, 0, len(list))
	for _, v := range list {
		out = append(out, viewBody{
			ID: v.ID, VisitorID: v.VisitorID, UserID: v.UserID, At: v.At, Path: v.Path, Referrer: v.Referrer,
			IP: v.IP, Country: v.Country, UserAgent: v.UserAgent, Bot: v.Bot,
		})
	}

	return out
}

func counts(list []domain.Count) []count {
	out := make([]count, 0, len(list))
	for _, c := range list {
		out = append(out, count{Key: c.Key, N: c.N})
	}

	return out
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

func timezone(r *http.Request) (*time.Location, error) {
	name := r.Header.Get(timezoneHeader)
	if name == "" {
		return time.UTC, nil
	}

	loc, err := time.LoadLocation(name)
	if err != nil || len(name) > 64 {
		return nil, httpx.NewError(http.StatusBadRequest, "unknown time zone")
	}

	return loc, nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, err.Error())
	}

	return nil
}
