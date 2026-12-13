package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/text"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	instrumentation = "github.com/aretedu/mneme-audio/internal/speech"
	contentType     = "audio/ogg"
)

var spoken = telemetry.Counter(
	instrumentation, "mneme.audio.spoken_seconds", "s", "Seconds of speech synthesized, by voice and purpose",
)

type Service struct {
	voices     map[string]domain.Voice
	ordered    []domain.Voice
	engine     Engine
	phonemizer Phonemizer
	encoder    Encoder
	repo       Repository
	clock      Clock
	cfg        config.Config
	slots      chan struct{}
	expired    atomic.Int64
}

var _ Speaker = (*Service)(nil)

func NewService(
	cfg config.Config, voices []domain.Voice, engine Engine, phonemizer Phonemizer, encoder Encoder,
	repo Repository, clock Clock,
) *Service {
	s := &Service{
		voices:     make(map[string]domain.Voice, len(voices)),
		ordered:    voices,
		engine:     engine,
		phonemizer: phonemizer,
		encoder:    encoder,
		repo:       repo,
		clock:      clock,
		cfg:        cfg,
		slots:      make(chan struct{}, max(1, cfg.Concurrency)),
	}
	for _, v := range voices {
		s.voices[v.ID] = v
	}

	return s
}

func (s *Service) Voices() []domain.Voice {
	return s.ordered
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Preview(ctx context.Context, ownerID uuid.UUID, req SpeechRequest) ([]byte, error) {
	if err := s.checkText(req.Text, s.cfg.MaxPreviewRunes); err != nil {
		return nil, err
	}

	voice, params, err := s.resolve(ctx, ownerID, req)
	if err != nil {
		return nil, err
	}

	audio, err := s.render(ctx, ownerID, voice, params, req.Text, s.cfg.QueueWait)
	if err != nil {
		return nil, err
	}

	spoken.Add(ctx, int64(audio.Duration().Seconds()+0.5), metric.WithAttributes(
		attribute.String("mneme.voice", voice.ID), attribute.String("mneme.purpose", "preview"),
	))

	return s.encoder.Encode(ctx, audio)
}

func (s *Service) Render(ctx context.Context, ownerID uuid.UUID, req SpeechRequest) (Audio, error) {
	if err := s.checkText(req.Text, s.cfg.MaxTextRunes); err != nil {
		return Audio{}, err
	}

	voice, params, err := s.resolve(ctx, ownerID, req)
	if err != nil {
		return Audio{}, err
	}

	audio, err := s.render(ctx, ownerID, voice, params, req.Text, 0)
	if err == nil {
		spoken.Add(ctx, int64(audio.Duration().Seconds()+0.5), metric.WithAttributes(
			attribute.String("mneme.voice", voice.ID), attribute.String("mneme.purpose", "lesson"),
		))
	}

	return audio, err
}

func (s *Service) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (int, error) {
	return s.repo.DeleteOwner(ctx, ownerID)
}

func (s *Service) ListCharacters(ctx context.Context, ownerID uuid.UUID) ([]domain.Character, error) {
	return s.repo.ListCharacters(ctx, ownerID)
}

func (s *Service) CreateCharacter(ctx context.Context, ownerID uuid.UUID, in CharacterInput) (domain.Character, error) {
	if err := s.knownVoice(in.VoiceID); err != nil {
		return domain.Character{}, err
	}

	count, err := s.repo.CountCharacters(ctx, ownerID)
	if err != nil {
		return domain.Character{}, err
	}

	if count >= s.cfg.MaxCharacters {
		return domain.Character{}, &domain.ValidationError{
			Message: fmt.Sprintf("you can have at most %d characters", s.cfg.MaxCharacters),
		}
	}

	c, err := domain.NewCharacter(uuid.NewV7(), ownerID, in.Name, in.VoiceID, in.Params.Normalized(), s.now())
	if err != nil {
		return domain.Character{}, err
	}

	if err := s.repo.InsertCharacter(ctx, c); err != nil {
		return domain.Character{}, err
	}

	return c, nil
}

func (s *Service) UpdateCharacter(
	ctx context.Context, ownerID, id uuid.UUID, in CharacterInput,
) (domain.Character, error) {
	if err := s.knownVoice(in.VoiceID); err != nil {
		return domain.Character{}, err
	}

	c, err := s.repo.GetCharacter(ctx, ownerID, id)
	if err != nil {
		return domain.Character{}, err
	}

	if err := c.Edit(in.Name, in.VoiceID, in.Params.Normalized(), s.now()); err != nil {
		return domain.Character{}, err
	}

	if err := s.repo.UpdateCharacter(ctx, c); err != nil {
		return domain.Character{}, err
	}

	return c, nil
}

func (s *Service) DeleteCharacter(ctx context.Context, ownerID, id uuid.UUID) error {
	return s.repo.DeleteCharacter(ctx, ownerID, id)
}

func (s *Service) knownVoice(id string) error {
	if _, ok := s.voices[id]; !ok {
		return &domain.ValidationError{Message: fmt.Sprintf("voice %q is not available", id)}
	}

	return nil
}

func (s *Service) checkText(t string, limit int) error {
	if !utf8.ValidString(t) || strings.ContainsRune(t, 0) {
		return &domain.ValidationError{Message: "text is not valid"}
	}

	if utf8.RuneCountInString(t) > limit {
		return fmt.Errorf("%w: at most %d characters", domain.ErrTooLong, limit)
	}

	if strings.TrimSpace(t) == "" {
		return domain.ErrNothingToSay
	}

	return nil
}

func (s *Service) resolve(
	ctx context.Context, ownerID uuid.UUID, req SpeechRequest,
) (domain.Voice, domain.Params, error) {
	params := domain.DefaultParams()

	voiceID := req.Voice.VoiceID
	if req.Voice.CharacterID != nil {
		c, err := s.repo.GetCharacter(ctx, ownerID, *req.Voice.CharacterID)
		if err != nil {
			return domain.Voice{}, domain.Params{}, err
		}

		voiceID, params = c.VoiceID, c.Params
	}

	if voiceID == "" {
		voiceID = s.DefaultVoice(text.DetectLanguage(req.Text))
	}

	voice, ok := s.voices[voiceID]
	if !ok {
		return domain.Voice{}, domain.Params{}, fmt.Errorf("%w: %s", domain.ErrVoiceMissing, voiceID)
	}

	params = params.With(req.Params)
	if err := params.Validate(); err != nil {
		return domain.Voice{}, domain.Params{}, err
	}

	return voice, params.Normalized(), nil
}

func (s *Service) DefaultVoice(language string) string {
	for _, v := range s.ordered {
		if v.Language == language {
			return v.ID
		}
	}

	if len(s.ordered) > 0 {
		return s.ordered[0].ID
	}

	return ""
}

func (s *Service) render(
	ctx context.Context, ownerID uuid.UUID, primary domain.Voice, params domain.Params,
	input string, wait time.Duration,
) (Audio, error) {
	synth := &synthesis{service: s, owner: ownerID, params: params, wait: wait}
	defer synth.done()

	var out Audio
	spoke := false

	for _, piece := range text.Parse(input) {
		if piece.Text == "" {
			out = appendSilence(out, piece.Pause)
			continue
		}

		for _, sentence := range text.Sentences(piece.Text) {
			segments := text.Segments(sentence)
			inSentence := false

			for i, segment := range segments {
				chunk, err := synth.chunk(
					ctx, s.voiceFor(primary, segment.Language), segment.Speakable(i == len(segments)-1),
				)
				if err != nil {
					return Audio{}, err
				}

				if len(chunk.Samples) == 0 {
					continue
				}

				switch {
				case inSentence:
					out = appendSilence(out, segmentGap)
				case spoke:
					out = appendSilence(out, params.Pause)
				}

				out = appendAudio(out, chunk)
				spoke, inSentence = true, true
			}
		}
	}

	if !spoke {
		return Audio{}, domain.ErrNothingToSay
	}

	if params.Pitch != 0 {
		shifted, err := s.encoder.Shift(ctx, out, params.Pitch)
		if err != nil {
			return Audio{}, fmt.Errorf("shift pitch: %w", err)
		}

		out = shifted
	}

	return out, nil
}

func (s *Service) voiceFor(primary domain.Voice, language string) domain.Voice {
	if language == "" || language == primary.Language {
		return primary
	}

	if v, ok := s.voices[primary.Partners[language]]; ok {
		return v
	}

	for _, v := range s.ordered {
		if v.Language == language && v.Gender == primary.Gender {
			return v
		}
	}

	for _, v := range s.ordered {
		if v.Language == language {
			return v
		}
	}

	return primary
}

func (s *Service) phonemes(ctx context.Context, voice domain.Voice, sentence string) ([]rune, error) {
	switch voice.Phonemes {
	case domain.PhonemesText:
		allowed, err := s.engine.Tokens(voice)
		if err != nil {
			return nil, err
		}

		normalized := text.NormalizeUkrainian(sentence, allowed)
		if !hasLetter(normalized) {
			return nil, nil
		}

		return []rune(normalized), nil
	case domain.PhonemesEspeak:
		var b strings.Builder

		clauses := text.Clauses(sentence)
		for i, clause := range clauses {
			ph, err := s.phonemizer.Phonemize(ctx, voice.EspeakVoice, clause.Text)
			if err != nil {
				return nil, fmt.Errorf("phonemize: %w", err)
			}

			if strings.TrimSpace(ph) == "" {
				continue
			}

			b.WriteString(ph)
			b.WriteString(clause.Punct)

			if i < len(clauses)-1 {
				b.WriteByte(' ')
			}
		}

		out := strings.TrimSpace(b.String())
		if !hasLetter(out) {
			return nil, nil
		}

		return []rune(out), nil
	}

	return nil, fmt.Errorf("voice %s has unknown phonemes %q", voice.ID, voice.Phonemes)
}

func (s *Service) acquire(ctx context.Context, wait time.Duration) (func(), error) {
	if wait <= 0 {
		select {
		case s.slots <- struct{}{}:
			return func() { <-s.slots }, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case s.slots <- struct{}{}:
		return func() { <-s.slots }, nil
	case <-timer.C:
		return nil, domain.ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func appendSilence(a Audio, seconds float64) Audio {
	if seconds <= 0 {
		return a
	}

	rate := a.Rate
	if rate == 0 {
		rate = DefaultRate
		a.Rate = rate
	}

	a.Samples = append(a.Samples, make([]float32, int(seconds*float64(rate)))...)

	return a
}

func appendAudio(a, b Audio) Audio {
	if a.Rate == 0 {
		a.Rate = b.Rate
	}

	if b.Rate != a.Rate {
		b = Resample(b, a.Rate)
	}

	a.Samples = append(a.Samples, b.Samples...)

	return a
}

const DefaultRate = 22050

func Resample(a Audio, rate int) Audio {
	if a.Rate == rate || a.Rate == 0 || len(a.Samples) == 0 {
		a.Rate = rate
		return a
	}

	n := int(int64(len(a.Samples)) * int64(rate) / int64(a.Rate))
	out := make([]float32, n)

	step := float64(a.Rate) / float64(rate)
	for i := range out {
		pos := float64(i) * step
		j := int(pos)
		frac := float32(pos - float64(j))

		next := j + 1
		if next >= len(a.Samples) {
			next = len(a.Samples) - 1
		}

		out[i] = a.Samples[j]*(1-frac) + a.Samples[next]*frac
	}

	return Audio{Samples: out, Rate: rate}
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}

	return false
}

const maxBrowse = 50

func (s *Service) PublishCharacter(ctx context.Context, ownerID, id uuid.UUID, public bool) (domain.Character, error) {
	var publishedAt *time.Time

	if public {
		now := s.now()
		publishedAt = &now
	}

	if err := s.repo.SetPublic(ctx, ownerID, id, publishedAt, s.now()); err != nil {
		return domain.Character{}, err
	}

	return s.repo.GetCharacter(ctx, ownerID, id)
}

func (s *Service) BrowseCharacters(ctx context.Context, query string, limit, offset int) ([]domain.Character, error) {
	limit = min(max(limit, 1), maxBrowse+1)
	offset = min(max(offset, 0), 10000)

	if utf8.RuneCountInString(query) > 100 {
		return nil, &domain.ValidationError{Message: "query is too long"}
	}

	return s.repo.ListPublic(ctx, query, limit, offset)
}

func (s *Service) CopyCharacter(ctx context.Context, ownerID, id uuid.UUID) (domain.Character, error) {
	source, err := s.repo.GetPublic(ctx, id)
	if err != nil {
		return domain.Character{}, err
	}

	if source.OwnerID == ownerID {
		return domain.Character{}, &domain.ValidationError{Message: "this character is already yours"}
	}

	count, err := s.repo.CountCharacters(ctx, ownerID)
	if err != nil {
		return domain.Character{}, err
	}

	if count >= s.cfg.MaxCharacters {
		return domain.Character{}, &domain.ValidationError{
			Message: fmt.Sprintf("you can have at most %d characters", s.cfg.MaxCharacters),
		}
	}

	copied := source.CopyFor(uuid.NewV7(), ownerID, s.now())
	if err := s.repo.InsertCharacter(ctx, copied); err != nil {
		return domain.Character{}, err
	}

	if err := s.repo.IncrementCopies(ctx, source.ID); err != nil {
		slog.WarnContext(ctx, "character copy not counted", "character_id", source.ID.String(), "err", err)
	}

	return copied, nil
}
