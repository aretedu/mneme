package format_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/transfer/format"
)

var limits = format.DefaultLimits()

func TestParseDelimited(t *testing.T) {
	raw := "\xEF\xBB\xBFQuestion,Answer,tags\nhello,привіт,x\n\n\"multi\nline\",\"with, comma\"\n"

	cards, err := format.ParseDelimited([]byte(raw), ',', limits)

	require.NoError(t, err)
	require.Equal(t, []format.Card{{Question: "hello", Answer: "привіт"}, {Question: "multi\nline", Answer: "with, comma"}}, cards)
}

func TestParseDelimitedWithoutHeaderAndTabs(t *testing.T) {
	cards, err := format.ParseDelimited([]byte("a\tb\nc\td\n"), '\t', limits)

	require.NoError(t, err)
	require.Len(t, cards, 2)
	require.Equal(t, "a", cards[0].Question)
}

func TestParseDelimitedRejects(t *testing.T) {
	small := limits
	small.MaxCards = 2
	small.MaxTextBytes = 64
	tests := []struct {
		name    string
		raw     string
		limits  format.Limits
		message string
	}{
		{"single column", "only-question\n", limits, "line 1: expected a question and an answer"},
		{"broken quotes", "\"a,b\n", limits, "line 1:"},
		{"too many cards", "a,b\nc,d\ne,f\n", small, "more than 2 cards"},
		{"too large", strings.Repeat("a,b\n", 40), small, "larger than 64 bytes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := format.ParseDelimited([]byte(tt.raw), ',', tt.limits)

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestWriteDelimitedNeutralizesFormulas(t *testing.T) {
	var buf bytes.Buffer
	cards := []format.Card{
		{Question: "=HYPERLINK(\"http://evil\")", Answer: "+1"},
		{Question: "-2", Answer: "@SUM(A1)"},
		{Question: "\tTab", Answer: "safe = fine"},
	}

	require.NoError(t, format.WriteDelimited(&buf, ',', cards))

	out := buf.String()
	require.True(t, strings.HasPrefix(out, "question,answer\n"))
	require.Contains(t, out, `"'=HYPERLINK(""http://evil"")",'+1`)
	require.Contains(t, out, "'-2,'@SUM(A1)")
	require.Contains(t, out, "'\tTab,safe = fine")

	back, err := format.ParseDelimited(buf.Bytes(), ',', limits)
	require.NoError(t, err)
	require.Len(t, back, 3)
}

func doc(cards ...format.Card) format.Document {
	return format.Document{Format: format.DocumentFormat, Version: 1, Deck: format.Deck{Name: "Go", Description: "basics"}, Cards: cards}
}

func TestJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	original := doc(format.Card{Question: "Q", Answer: "A"})
	require.NoError(t, format.WriteJSON(&buf, original))

	got, err := format.ParseJSON(buf.Bytes(), limits)

	require.NoError(t, err)
	require.Equal(t, original, got)
}

func TestParseJSONRejects(t *testing.T) {
	tests := []struct {
		name, raw, message string
	}{
		{"unknown field", `{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[],"script":"rm -rf /"}`, "unknown field"},
		{"trailing data", `{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[]} {}`, "single JSON document"},
		{"wrong format", `{"format":"anki","version":1,"deck":{"name":"x"},"cards":[]}`, `format must be "mneme-deck"`},
		{"future version", `{"format":"mneme-deck","version":2,"deck":{"name":"x"},"cards":[]}`, "version 2 is not supported"},
		{"wrong type", `{"format":"mneme-deck","version":"1","deck":{"name":"x"},"cards":[]}`, "wrong type"},
		{"syntax", `{"format":`, "not a valid mneme JSON deck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := format.ParseJSON([]byte(tt.raw), limits)

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestYAMLRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	original := doc(format.Card{Question: "Q: with colon", Answer: "- dash\nmulti"})
	require.NoError(t, format.WriteYAML(&buf, original))

	got, err := format.ParseYAML(buf.Bytes(), limits)

	require.NoError(t, err)
	require.Equal(t, original, got)
}

func TestParseYAMLRejectsDangerousDocuments(t *testing.T) {
	header := "format: mneme-deck\nversion: 1\ndeck:\n  name: x\n"
	laughs := "a: &a [\"lol\",\"lol\",\"lol\",\"lol\",\"lol\",\"lol\",\"lol\",\"lol\",\"lol\"]\nb: &b [*a,*a,*a,*a,*a,*a,*a,*a,*a]\nc: &c [*b,*b,*b,*b,*b,*b,*b,*b,*b]\n"
	tests := []struct {
		name, raw, message string
	}{
		{"billion laughs", laughs, "anchors and aliases"},
		{"alias in cards", header + "cards:\n  - &q {question: a, answer: b}\n  - *q\n", "anchors and aliases"},
		{"custom tag", header + "cards:\n  - question: !shell 'rm -rf /'\n    answer: b\n", "tag \"!shell\" is not allowed"},
		{"binary tag", header + "cards:\n  - question: !!binary aGVsbG8=\n    answer: b\n", "is not allowed"},
		{"python object", header + "cards: !!python/object/apply:os.system ['id']\n", "is not allowed"},
		{"merge key", header + "cards:\n  - <<: {question: a}\n    answer: b\n", "merge keys"},
		{"deep nesting", header + "cards: [[[[[[[[[[[[x]]]]]]]]]]]]\n", "nested too deeply"},
		{"two documents", header + "cards: []\n---\nmore: true\n", "single YAML document"},
		{"unknown field", header + "cards: []\nhook: x\n", "not a valid mneme YAML deck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := format.ParseYAML([]byte(tt.raw), limits)

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestValidate(t *testing.T) {
	long := strings.Repeat("я", format.MaxFieldRunes+1)
	got, err := format.Validate(doc(format.Card{Question: "  Q ", Answer: " A "}), limits, false)
	require.NoError(t, err)
	require.Equal(t, "Q", got.Cards[0].Question)

	_, err = format.Validate(doc(
		format.Card{Question: "", Answer: "a"},
		format.Card{Question: "q", Answer: " "},
		format.Card{Question: long, Answer: "a"},
		format.Card{Question: "q\x00", Answer: "a"},
		format.Card{Question: "q", Answer: "a", Image: "images/x.jpg"},
		format.Card{Question: "q", Answer: "\xff"},
	), limits, false)
	require.ErrorIs(t, err, format.ErrInvalid)
	msg := err.Error()
	require.Contains(t, msg, "card 1: question is empty")
	require.Contains(t, msg, "card 2: answer is empty")
	require.Contains(t, msg, "card 3: question is longer than 5000 characters")
	require.Contains(t, msg, "card 4: not valid text")
	require.Contains(t, msg, "card 5: images can only be imported from a zip archive")
	require.Contains(t, msg, "and 1 more")

	_, err = format.Validate(doc(), limits, false)
	require.ErrorContains(t, err, "no cards")

	_, err = format.Validate(doc(format.Card{Question: "q", Answer: "a", Image: "../../etc/passwd"}), limits, true)
	require.ErrorContains(t, err, "image must be a file in the images folder")
}

type entry struct {
	name   string
	body   []byte
	method uint16
	flags  uint16
}

func zipOf(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	w.RegisterCompressor(99, func(out io.Writer) (io.WriteCloser, error) { return nopCloser{out}, nil })
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: e.method, Flags: e.flags}
		f, err := w.CreateHeader(h)
		require.NoError(t, err)
		_, err = f.Write(e.body)
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	return buf.Bytes()
}

func deckJSON(t *testing.T, d format.Document) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, format.WriteJSON(&buf, d))
	return buf.Bytes()
}

func TestArchiveRoundTrip(t *testing.T) {
	original := doc(format.Card{Question: "Q", Answer: "A", Image: "images/0001.jpg"}, format.Card{Question: "Q2", Answer: "A2"})
	var buf bytes.Buffer
	require.NoError(t, format.WriteArchive(&buf, original, []format.ArchiveImage{{
		Name: "images/0001.jpg",
		Open: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("jpeg")), nil },
	}}))

	got, err := format.ReadArchive(buf.Bytes(), limits)

	require.NoError(t, err)
	require.Equal(t, original, got.Document)
	require.Equal(t, map[string][]byte{"images/0001.jpg": []byte("jpeg")}, got.Images)
}

func TestReadArchiveIgnoresUnexpectedEntriesWithoutReadingThem(t *testing.T) {
	d := deckJSON(t, doc(format.Card{Question: "Q", Answer: "A"}))
	raw := zipOf(t,
		entry{name: "deck.json", body: d, method: zip.Deflate},
		entry{name: "../../etc/cron.d/evil", body: []byte("* * * * * root sh"), method: zip.Deflate},
		entry{name: "/abs/path", body: []byte("x"), method: zip.Deflate},
		entry{name: "images/../deck.json", body: []byte("x"), method: zip.Deflate},
		entry{name: "__MACOSX/._deck.json", body: []byte("x"), method: zip.Deflate},
		entry{name: "nested.zip", body: []byte("PK"), method: zip.Store},
	)

	got, err := format.ReadArchive(raw, limits)

	require.NoError(t, err)
	require.Len(t, got.Document.Cards, 1)
	require.Empty(t, got.Images)
}

func TestReadArchiveRejects(t *testing.T) {
	cardWithImage := deckJSON(t, doc(format.Card{Question: "Q", Answer: "A", Image: "images/a.png"}))
	plain := deckJSON(t, doc(format.Card{Question: "Q", Answer: "A"}))
	bomb := bytes.Repeat([]byte{0}, 3<<20)
	small := limits
	small.MaxImageBytes = 10
	small.MaxArchiveExtracted = 1 << 10

	tests := []struct {
		name    string
		raw     []byte
		limits  format.Limits
		message string
	}{
		{"not zip", []byte("plain text"), limits, "not a valid zip"},
		{"no deck", zipOf(t, entry{name: "images/a.png", body: []byte("x")}), limits, "has no deck.json"},
		{"missing image", zipOf(t, entry{name: "deck.json", body: cardWithImage, method: zip.Deflate}), limits, "image images/a.png is not in the archive"},
		{"duplicate", zipOf(t, entry{name: "deck.json", body: plain}, entry{name: "deck.json", body: plain}), limits, "contains deck.json twice"},
		{"encrypted", zipOf(t, entry{name: "deck.json", body: plain, flags: 1}), limits, "encrypted"},
		{"unsupported method", zipOf(t, entry{name: "deck.json", body: plain, method: 99}), limits, "unsupported compression"},
		{"image too large", zipOf(t, entry{name: "deck.json", body: cardWithImage}, entry{name: "images/a.png", body: bytes.Repeat([]byte("x"), 11)}), small, "larger than 10 bytes"},
		{"zip bomb by ratio", zipOf(t, entry{name: "deck.json", body: cardWithImage, method: zip.Deflate}, entry{name: "images/a.png", body: bomb, method: zip.Deflate}), limits, "compressed suspiciously well"},
		{"too much extracted", zipOf(t, entry{name: "deck.json", body: append(plain, bytes.Repeat([]byte(" "), 2<<10)...)}), small, "unpacks to more than"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := format.ReadArchive(tt.raw, tt.limits)

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestReadArchiveLimitsEntriesEvenWhenHeadersLie(t *testing.T) {
	d := deckJSON(t, doc(format.Card{Question: "Q", Answer: "A", Image: "images/a.png"}))
	raw := zipOf(t, entry{name: "deck.json", body: d}, entry{name: "images/a.png", body: bytes.Repeat([]byte("x"), 64)})
	small := limits
	small.MaxImageBytes = 32

	_, err := format.ReadArchive(raw, small)

	require.ErrorContains(t, err, "larger than 32 bytes")
}

func FuzzParsers(f *testing.F) {
	f.Add([]byte("question,answer\na,b\n"))
	f.Add([]byte(`{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[{"question":"a","answer":"b"}]}`))
	f.Add([]byte("format: mneme-deck\nversion: 1\ndeck: {name: x}\ncards: [{question: a, answer: b}]\n"))
	f.Add([]byte("a: &a [1]\nb: *a\n"))
	lim := format.DefaultLimits()
	lim.MaxTextBytes = 1 << 14
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _ = format.ParseDelimited(raw, ',', lim)
		if d, err := format.ParseJSON(raw, lim); err == nil {
			_, _ = format.Validate(d, lim, false)
		}
		if d, err := format.ParseYAML(raw, lim); err == nil {
			_, _ = format.Validate(d, lim, false)
		}
		_, _ = format.ReadArchive(raw, lim)
	})
}

type nopCloser struct {
	io.Writer
}

func (nopCloser) Close() error { return nil }

func TestErrorShowsFirstProblems(t *testing.T) {
	err := &format.Error{Problems: []string{"a", "b", "c", "d", "e", "f", "g"}}

	require.Equal(t, "a; b; c; d; e; and 2 more", err.Error())
	require.Equal(t, "x", fmt.Sprint(&format.Error{Problems: []string{"x"}}))
}
