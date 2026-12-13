package fetch

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var (
	ErrURL       = errors.New("only public https links are allowed")
	ErrBlocked   = errors.New("the link points to a private network")
	ErrTooLarge  = errors.New("the file behind the link is too large")
	ErrType      = errors.New("the link does not point to an allowed file type")
	ErrUnreached = errors.New("the link could not be downloaded")
)

type Options struct {
	Timeout      time.Duration
	MaxBytes     int64
	MaxRedirects int
	UserAgent    string
}

func DefaultOptions() Options {
	return Options{Timeout: 15 * time.Second, MaxBytes: 10 << 20, MaxRedirects: 3, UserAgent: "mneme-fetch/1"}
}

type Client struct {
	http    *http.Client
	opts    Options
	deny    func(netip.Addr) bool
	anyPort bool
}

func New(opts Options) *Client {
	return newClient(opts, denied, false, nil)
}

func newClient(opts Options, deny func(netip.Addr) bool, anyPort bool, tlsConfig *tls.Config) *Client {
	c := &Client{opts: opts, deny: deny, anyPort: anyPort}
	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: c.control}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       tlsConfig,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: opts.Timeout,
		MaxIdleConns:          16,
		IdleConnTimeout:       30 * time.Second,
	}
	c.http = &http.Client{
		Transport: otelhttp.NewTransport(transport),
		Timeout:   opts.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > opts.MaxRedirects {
				return fmt.Errorf("%w: too many redirects", ErrUnreached)
			}

			return c.check(req.URL)
		},
	}

	return c
}

func (c *Client) control(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return ErrBlocked
	}

	if c.deny(addrPort.Addr().Unmap()) {
		return ErrBlocked
	}

	return nil
}

type File struct {
	Data        []byte
	ContentType string
}

func (c *Client) Get(ctx context.Context, raw string, allowed func(contentType string) bool) (File, error) {
	u, err := c.parse(raw)
	if err != nil {
		return File{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return File{}, ErrURL
	}

	req.Header.Set("User-Agent", c.opts.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrBlocked) || errors.Is(err, ErrURL) {
			return File{}, ErrBlocked
		}

		return File{}, ErrUnreached
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return File{}, fmt.Errorf("%w: status %d", ErrUnreached, resp.StatusCode)
	}

	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if allowed != nil && !allowed(mediaType) {
		return File{}, ErrType
	}

	if resp.ContentLength > c.opts.MaxBytes {
		return File{}, ErrTooLarge
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, c.opts.MaxBytes+1))
	if err != nil {
		return File{}, ErrUnreached
	}

	if int64(len(data)) > c.opts.MaxBytes {
		return File{}, ErrTooLarge
	}

	return File{Data: data, ContentType: mediaType}, nil
}

func Valid(raw string) error {
	_, err := (&Client{deny: denied}).parse(raw)
	return err
}

func (c *Client) parse(raw string) (*url.URL, error) {
	if len(raw) > 2048 {
		return nil, ErrURL
	}

	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, ErrURL
	}

	if err := c.check(u); err != nil {
		return nil, err
	}

	return u, nil
}

func (c *Client) check(u *url.URL) error {
	if u.Scheme != "https" || u.Host == "" || u.User != nil {
		return ErrURL
	}

	if port := u.Port(); !c.anyPort && port != "" && port != "443" {
		return ErrURL
	}

	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".local") {
		return ErrBlocked
	}

	if addr, err := netip.ParseAddr(host); err == nil && c.deny(addr.Unmap()) {
		return ErrBlocked
	}

	return nil
}

var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func denied(addr netip.Addr) bool {
	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() || addr.IsMulticast() {
		return true
	}

	for _, prefix := range reserved {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
