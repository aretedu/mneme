package domain

import (
	"errors"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const (
	MaxPath      = 512
	MaxReferrer  = 512
	MaxUserAgent = 512
)

var ErrNotFound = errors.New("visitor not found")

var (
	botAgent = regexp.MustCompile(
		`(?i)` +
			`bot|crawl|spider|slurp|scrape|preview|headless|lighthouse|pagespeed|` +
			`facebookexternalhit|curl|wget|python|go-http|java/|okhttp|axios|` +
			`node-fetch|httpclient`,
	)
	maskedPrefix = []string{"/shared/", "/connect/"}
)

type Visitor struct {
	ID          uuid.UUID
	UserID      *uuid.UUID
	FirstSeenAt time.Time
	LastSeenAt  time.Time
	IP          string
	Country     string
	UserAgent   string
	Bot         bool
	Views       int
}

type View struct {
	ID        uuid.UUID
	VisitorID uuid.UUID
	UserID    *uuid.UUID
	At        time.Time
	Path      string
	Referrer  string
	IP        string
	Country   string
	UserAgent string
	Bot       bool
}

type Hit struct {
	VisitorID uuid.UUID
	UserID    *uuid.UUID
	Path      string
	Referrer  string
	IP        string
	Country   string
	UserAgent string
	Automated bool
}

type Count struct {
	Key string
	N   int
}

type Day struct {
	Day      time.Time
	Visitors int
	Views    int
}

type Summary struct {
	Visitors  int
	Guests    int
	Users     int
	Views     int
	Bots      int
	Days      []Day
	Paths     []Count
	Referrers []Count
	Countries []Count
}

type Kind string

const (
	KindAll    Kind = ""
	KindGuests Kind = "guests"
	KindUsers  Kind = "users"
	KindBots   Kind = "bots"
)

func ParseKind(s string) (Kind, bool) {
	switch k := Kind(s); k {
	case KindAll, KindGuests, KindUsers, KindBots:
		return k, true
	}

	return "", false
}

type Filter struct {
	Kind     Kind
	IP       string
	Before   time.Time
	BeforeID uuid.UUID
	Limit    int
}

func NormalizePath(raw string) (string, bool) {
	if raw == "" || raw[0] != '/' || strings.HasPrefix(raw, "//") {
		return "", false
	}

	u, err := url.Parse(raw)
	if err != nil || u.Host != "" || u.Scheme != "" {
		return "", false
	}

	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}

	for _, prefix := range maskedPrefix {
		if strings.HasPrefix(path, prefix) && len(path) > len(prefix) {
			path = prefix + "*"
		}
	}

	return truncate(path, MaxPath), true
}

func NormalizeReferrer(raw, ownOrigin string) string {
	if raw == "" {
		return ""
	}

	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}

	origin := u.Scheme + "://" + u.Host
	if strings.EqualFold(origin, ownOrigin) {
		return ""
	}

	return truncate(origin+u.EscapedPath(), MaxReferrer)
}

func NormalizeIP(raw string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}

	return addr.Unmap().String()
}

func NormalizeCountry(raw string) string {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if len(c) != 2 || c[0] < 'A' || c[0] > 'Z' || ((c[1] < 'A' || c[1] > 'Z') && (c[1] < '0' || c[1] > '9')) {
		return ""
	}

	return c
}

func NormalizeUserAgent(raw string) string {
	return truncate(strings.TrimSpace(raw), MaxUserAgent)
}

func IsBot(userAgent string, automated bool) bool {
	return automated || userAgent == "" || botAgent.MatchString(userAgent)
}

func truncate(s string, limit int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}

	if utf8.RuneCountInString(s) <= limit {
		return s
	}

	return string([]rune(s)[:limit])
}
