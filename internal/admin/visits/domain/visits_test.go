package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/aretedu/mneme/internal/admin/visits/domain"
)

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		raw  string
		want string
		ok   bool
	}{
		{raw: "/", want: "/", ok: true},
		{raw: "/registry?q=польська", want: "/registry", ok: true},
		{raw: "/deck/x#top", want: "/deck/x", ok: true},
		{raw: "/shared/abcdefghijklmnopqrstu", want: "/shared/*", ok: true},
		{raw: "/connect/X7KUTGIQJIQLJYWHTPCYPYGKCR", want: "/connect/*", ok: true},
		{raw: "/shared/", want: "/shared/", ok: true},
		{raw: "", ok: false},
		{raw: "registry", ok: false},
		{raw: "//evil.example/x", ok: false},
		{raw: "https://evil.example/x", ok: false},
	}

	for _, tt := range tests {
		got, ok := domain.NormalizePath(tt.raw)
		assert.Equal(t, tt.ok, ok, tt.raw)
		assert.Equal(t, tt.want, got, tt.raw)
	}

	long, ok := domain.NormalizePath("/" + strings.Repeat("я", 1000))
	assert.True(t, ok)
	assert.LessOrEqual(t, len([]rune(long)), domain.MaxPath)
}

func TestNormalizeReferrer(t *testing.T) {
	own := "https://mneme.handziur.com"

	assert.Equal(t, "https://www.google.com/", domain.NormalizeReferrer("https://www.google.com/?q=secret", own))
	assert.Equal(t, "https://t.me/channel", domain.NormalizeReferrer("https://t.me/channel#x", own))
	assert.Empty(t, domain.NormalizeReferrer("https://mneme.handziur.com/registry", own))
	assert.Empty(t, domain.NormalizeReferrer("javascript:alert(1)", own))
	assert.Empty(t, domain.NormalizeReferrer("not a url", own))
	assert.Empty(t, domain.NormalizeReferrer("", own))
}

func TestNormalizeIPAndCountry(t *testing.T) {
	assert.Equal(t, "203.0.113.7", domain.NormalizeIP(" 203.0.113.7 "))
	assert.Equal(t, "203.0.113.7", domain.NormalizeIP("::ffff:203.0.113.7"))
	assert.Equal(t, "2001:db8::1", domain.NormalizeIP("2001:db8::1"))
	assert.Empty(t, domain.NormalizeIP("203.0.113.7, 10.0.0.1"))
	assert.Empty(t, domain.NormalizeIP("<script>"))

	assert.Equal(t, "UA", domain.NormalizeCountry("ua"))
	assert.Equal(t, "T1", domain.NormalizeCountry("T1"))
	assert.Empty(t, domain.NormalizeCountry("UKR"))
	assert.Empty(t, domain.NormalizeCountry("1A"))
}

func TestIsBot(t *testing.T) {
	browser := "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"

	assert.False(t, domain.IsBot(browser, false))
	assert.True(t, domain.IsBot(browser, true))
	assert.True(t, domain.IsBot("Mozilla/5.0 (compatible; Googlebot/2.1)", false))
	assert.True(t, domain.IsBot("Mozilla/5.0 HeadlessChrome/140.0", false))
	assert.True(t, domain.IsBot("curl/8.10", false))
	assert.True(t, domain.IsBot("", false))
}

func TestParseKind(t *testing.T) {
	for _, k := range []string{"", "guests", "users", "bots"} {
		_, ok := domain.ParseKind(k)
		assert.True(t, ok, k)
	}

	_, ok := domain.ParseKind("admins")
	assert.False(t, ok)
}
