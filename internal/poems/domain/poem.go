package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/verse"
)

const (
	MaxTitleRunes  = 200
	MaxAuthorRunes = 200
	MaxSourceRunes = 500
	MaxTextRunes   = 20000
	MaxLineRunes   = 300
	MaxLines       = 1000
	MaxStanzas     = 300
	MaxPoems       = 2000
)

type Authorship string

const (
	AuthorshipOwn   Authorship = "own"
	AuthorshipOther Authorship = "other"
)

var voicePattern = regexp.MustCompile(
	`^(character:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|voice:[a-z0-9][a-z0-9-]{0,39})$`,
)

type Poem struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	FolderID   *uuid.UUID
	Title      string
	Author     string
	Authorship Authorship
	Language   string
	Source     string
	Text       string
	Voice      string
	FirstLine  string
	Stanzas    int
	Lines      int
	Version    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Input struct {
	Title      string
	Author     string
	Authorship string
	Language   string
	Source     string
	Text       string
	Voice      string
}

func New(id, userID uuid.UUID, folderID *uuid.UUID, in Input, now time.Time) (Poem, error) {
	p := Poem{ID: id, UserID: userID, FolderID: folderID, Version: 1, CreatedAt: now}
	if err := p.Edit(in, now); err != nil {
		return Poem{}, err
	}

	return p, nil
}

func (p *Poem) Edit(in Input, now time.Time) error {
	text := verse.Normalize(in.Text)

	parsed := verse.Parse(text)
	switch {
	case !utf8.ValidString(in.Text) || !utf8.ValidString(in.Title) ||
		!utf8.ValidString(in.Author) || !utf8.ValidString(in.Source):
		return &ValidationError{Message: "the poem is not valid text"}
	case len(parsed.Lines) == 0:
		return &ValidationError{Message: "the poem text is required"}
	case utf8.RuneCountInString(text) > MaxTextRunes:
		return &ValidationError{Message: "the poem is too long: at most 20000 characters"}
	case len(parsed.Lines) > MaxLines:
		return &ValidationError{Message: "the poem has too many lines: at most 1000"}
	case len(parsed.Stanzas) > MaxStanzas:
		return &ValidationError{Message: "the poem has too many stanzas: at most 300"}
	}

	for _, l := range parsed.Lines {
		if utf8.RuneCountInString(l.Text) > MaxLineRunes {
			return &ValidationError{Message: "a line is too long: at most 300 characters"}
		}
	}

	title := clean(in.Title)
	if title == "" {
		title = strings.TrimRight(truncate(clean(verse.Plain(parsed.Lines[0].Text)), MaxTitleRunes), " ,.;:-–—…")
		if title == "" {
			title = "***"
		}
	}

	author := clean(in.Author)

	source := clean(in.Source)
	switch {
	case utf8.RuneCountInString(title) > MaxTitleRunes:
		return &ValidationError{Message: "the title is too long"}
	case utf8.RuneCountInString(author) > MaxAuthorRunes:
		return &ValidationError{Message: "the author is too long"}
	case utf8.RuneCountInString(source) > MaxSourceRunes:
		return &ValidationError{Message: "the source is too long"}
	}

	authorship := Authorship(strings.TrimSpace(in.Authorship))
	if authorship == "" {
		authorship = AuthorshipOther
	}

	if authorship != AuthorshipOwn && authorship != AuthorshipOther {
		return &ValidationError{Message: "authorship must be own or other"}
	}

	language := strings.TrimSpace(in.Language)
	if language == "" {
		language = DetectLanguage(text)
	}

	if language != "uk" && language != "en" {
		return &ValidationError{Message: "language must be uk or en"}
	}

	voice := strings.TrimSpace(in.Voice)
	if voice != "" && !voicePattern.MatchString(voice) {
		return &ValidationError{Message: "voice must be a character or a voice reference"}
	}

	p.Title, p.Author, p.Authorship, p.Language, p.Source, p.Voice = title, author, authorship, language, source, voice
	p.Text = text
	p.FirstLine = truncate(parsed.Lines[0].Text, MaxLineRunes)
	p.Stanzas, p.Lines = len(parsed.Stanzas), len(parsed.Lines)
	p.UpdatedAt = now

	return nil
}

func (p Poem) Verse() verse.Poem {
	return verse.Parse(p.Text)
}

func DetectLanguage(text string) string {
	cyrillic, latin := 0, 0

	for _, r := range text {
		switch {
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}

	if latin > cyrillic {
		return "en"
	}

	return "uk"
}

func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n])
}
