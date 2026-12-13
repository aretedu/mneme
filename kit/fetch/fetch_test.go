package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidRejectsUnsafeLinks(t *testing.T) {
	for _, raw := range []string{
		"http://example.com/a.png",
		"ftp://example.com/a.png",
		"https://user:pass@example.com/a.png",
		"https://example.com:8443/a.png",
		"https://localhost/a.png",
		"https://metadata.google.internal/x",
		"https://127.0.0.1/a.png",
		"https://10.0.0.5/a.png",
		"https://169.254.169.254/latest",
		"https://[::1]/a.png",
		"https://[fd00::1]/a.png",
		"https://[::ffff:127.0.0.1]/a.png",
		"https://100.64.0.1/a.png",
		"https://" + strings.Repeat("a", 2100) + ".com",
	} {
		assert.Error(t, Valid(raw), raw)
	}

	assert.NoError(t, Valid("https://upload.wikimedia.org/a.png"))
	assert.NoError(t, Valid("https://1.1.1.1/a.png"))
}

func testClient(t *testing.T, server *httptest.Server, maxBytes int64, deny func(netip.Addr) bool) *Client {
	t.Helper()
	opts := DefaultOptions()
	opts.MaxBytes = maxBytes
	tlsConfig := server.Client().Transport.(*http.Transport).TLSClientConfig

	return newClient(opts, deny, true, tlsConfig)
}

func allowAll(netip.Addr) bool { return false }

func isImage(contentType string) bool { return strings.HasPrefix(contentType, "image/") }

func TestGetDownloadsAllowedFile(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png-bytes"))
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>"))
		case "/big":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte(strings.Repeat("x", 100)))
		case "/redirect":
			http.Redirect(w, r, "/a.png", http.StatusFound)
		case "/missing":
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := testClient(t, server, 64, allowAll)
	ctx := context.Background()

	file, err := client.Get(ctx, server.URL+"/a.png", isImage)
	require.NoError(t, err)
	assert.Equal(t, "image/png", file.ContentType)
	assert.Equal(t, []byte("png-bytes"), file.Data)

	file, err = client.Get(ctx, server.URL+"/redirect", isImage)
	require.NoError(t, err)
	assert.Equal(t, []byte("png-bytes"), file.Data)

	_, err = client.Get(ctx, server.URL+"/page", isImage)
	assert.ErrorIs(t, err, ErrType)
	_, err = client.Get(ctx, server.URL+"/big", isImage)
	assert.ErrorIs(t, err, ErrTooLarge)
	_, err = client.Get(ctx, server.URL+"/missing", isImage)
	assert.ErrorIs(t, err, ErrUnreached)
}

func TestGetBlocksPrivateAddressesAtDialTime(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("secret"))
	}))
	defer server.Close()
	client := testClient(t, server, 64, denied)
	url := strings.Replace(server.URL, "127.0.0.1", "loopback.test", 1)
	client.http.Transport = &rewriteHost{base: client.http.Transport}
	_, err := client.Get(context.Background(), url+"/a.png", isImage)
	assert.ErrorIs(t, err, ErrBlocked)
}

type rewriteHost struct{ base http.RoundTripper }

func (r *rewriteHost) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Host = strings.Replace(req.URL.Host, "loopback.test", "127.0.0.1", 1)

	return r.base.RoundTrip(req)
}

func TestDenied(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.1.1", "0.0.0.0", "::1", "fe80::1", "fc00::1", "224.0.0.1", "100.100.100.100"} {
		assert.True(t, denied(netip.MustParseAddr(raw)), raw)
	}

	for _, raw := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111"} {
		assert.False(t, denied(netip.MustParseAddr(raw)), raw)
	}
}
