package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrInvalid       = errors.New("invalid request")
	ErrVoiceMissing  = errors.New("voice is not available")
	ErrStorageFull   = errors.New("your library is full: delete files you no longer need to free up space")
	ErrBusy          = errors.New("too many speech requests right now, try again in a moment")
	ErrNothingToSay  = errors.New("there is nothing to say in this text")
	ErrTooLong       = errors.New("the text is too long")
	ErrConsentNeeded = errors.New("a voice sample needs the speaker's consent")
	ErrConflict      = errors.New("already exists")
)

const (
	MaxCharacterName = 60
	MinSpeed         = 0.5
	MaxSpeed         = 2.0
	MinPitch         = -6.0
	MaxPitch         = 6.0
	MaxSentencePause = 3.0
	DefaultPause     = 0.35
	DefaultExpress   = 0.5
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

type Phonemes string

const (
	PhonemesText   Phonemes = "text"
	PhonemesEspeak Phonemes = "espeak"
)

type Voice struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Language    string   `json:"language"`
	Gender      string   `json:"gender"`
	Engine      string   `json:"engine"`
	Model       string   `json:"model"`
	ModelFile   string   `json:"modelFile"`
	Speaker     int      `json:"speaker"`
	Phonemes    Phonemes `json:"phonemes"`
	EspeakVoice string   `json:"espeakVoice,omitempty"`
	License     string   `json:"license"`
	Attribution string   `json:"attribution,omitempty"`
	Source      string   `json:"source"`
	Archive     string   `json:"archive"`
	SHA256      string   `json:"sha256"`
}

type Params struct {
	Speed          float64 `json:"speed"`
	Pitch          float64 `json:"pitch"`
	Pause          float64 `json:"pause"`
	Expressiveness float64 `json:"expressiveness"`
}

func DefaultParams() Params {
	return Params{Speed: 1, Pitch: 0, Pause: DefaultPause, Expressiveness: DefaultExpress}
}

func (p Params) Validate() error {
	var problems []string
	if math.IsNaN(p.Speed) || p.Speed < MinSpeed || p.Speed > MaxSpeed {
		problems = append(problems, fmt.Sprintf("speed must be between %.1f and %.1f", MinSpeed, MaxSpeed))
	}
	if math.IsNaN(p.Pitch) || p.Pitch < MinPitch || p.Pitch > MaxPitch {
		problems = append(problems, fmt.Sprintf("pitch must be between %.0f and %.0f semitones", MinPitch, MaxPitch))
	}
	if math.IsNaN(p.Pause) || p.Pause < 0 || p.Pause > MaxSentencePause {
		problems = append(problems, fmt.Sprintf("pause must be between 0 and %.0f seconds", MaxSentencePause))
	}
	if math.IsNaN(p.Expressiveness) || p.Expressiveness < 0 || p.Expressiveness > 1 {
		problems = append(problems, "expressiveness must be between 0 and 1")
	}
	if len(problems) > 0 {
		return &ValidationError{Message: strings.Join(problems, "; ")}
	}
	return nil
}

func (p Params) Normalized() Params {
	snap := func(v, step float64) float64 { return math.Round(math.Round(v/step)*step*1000) / 1000 }
	return Params{
		Speed:          snap(p.Speed, 0.05),
		Pitch:          snap(p.Pitch, 0.5),
		Pause:          snap(p.Pause, 0.05),
		Expressiveness: snap(p.Expressiveness, 0.5),
	}
}

func (p Params) NoiseScale() float32 {
	switch e := p.Normalized().Expressiveness; {
	case e < 0.25:
		return 0.3
	case e > 0.75:
		return 0.95
	}
	return 0.667
}

type ParamsPatch struct {
	Speed          *float64 `json:"speed,omitempty"`
	Pitch          *float64 `json:"pitch,omitempty"`
	Pause          *float64 `json:"pause,omitempty"`
	Expressiveness *float64 `json:"expressiveness,omitempty"`
}

func (p Params) With(patch ParamsPatch) Params {
	if patch.Speed != nil {
		p.Speed = *patch.Speed
	}
	if patch.Pitch != nil {
		p.Pitch = *patch.Pitch
	}
	if patch.Pause != nil {
		p.Pause = *patch.Pause
	}
	if patch.Expressiveness != nil {
		p.Expressiveness = *patch.Expressiveness
	}
	return p
}

type Character struct {
	ID           uuid.UUID
	OwnerID      uuid.UUID
	Name         string
	VoiceID      string
	Params       Params
	SampleFileID *uuid.UUID
	ConsentAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	PublishedAt  *time.Time
	Copies       int
	Origin       *CharacterOrigin
}

type CharacterOrigin struct {
	CharacterID uuid.UUID
	AuthorID    uuid.UUID
}

func (c Character) Public() bool {
	return c.PublishedAt != nil
}

func (c Character) CopyFor(id, owner uuid.UUID, now time.Time) Character {
	origin := &CharacterOrigin{CharacterID: c.ID, AuthorID: c.OwnerID}
	if c.Origin != nil {
		origin.AuthorID = c.Origin.AuthorID
	}
	return Character{ID: id, OwnerID: owner, Name: c.Name, VoiceID: c.VoiceID, Params: c.Params, CreatedAt: now, UpdatedAt: now, Origin: origin}
}

func NewCharacter(id, owner uuid.UUID, name, voiceID string, params Params, now time.Time) (Character, error) {
	c := Character{ID: id, OwnerID: owner, CreatedAt: now}
	if err := c.Edit(name, voiceID, params, now); err != nil {
		return Character{}, err
	}
	return c, nil
}

func (c *Character) Edit(name, voiceID string, params Params, now time.Time) error {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return invalid("name is required")
	case utf8.RuneCountInString(name) > MaxCharacterName:
		return invalid("name is longer than %d characters", MaxCharacterName)
	case !utf8.ValidString(name):
		return invalid("name is not valid text")
	case strings.TrimSpace(voiceID) == "":
		return invalid("voice is required")
	}
	if err := params.Validate(); err != nil {
		return err
	}
	c.Name, c.VoiceID, c.Params, c.UpdatedAt = name, voiceID, params, now
	return nil
}

type VoiceRef struct {
	VoiceID     string
	CharacterID *uuid.UUID
}

func ParseVoiceRef(raw string) (VoiceRef, error) {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return VoiceRef{}, nil
	case strings.HasPrefix(raw, "character:"):
		id, err := uuid.Parse(strings.TrimPrefix(raw, "character:"))
		if err != nil || id == uuid.Nil() {
			return VoiceRef{}, invalid("character %q is not valid", raw)
		}
		return VoiceRef{CharacterID: &id}, nil
	case strings.HasPrefix(raw, "voice:"):
		return VoiceRef{VoiceID: strings.TrimPrefix(raw, "voice:")}, nil
	}
	return VoiceRef{VoiceID: raw}, nil
}

func (r VoiceRef) Empty() bool {
	return r.VoiceID == "" && r.CharacterID == nil
}

func (r VoiceRef) String() string {
	if r.CharacterID != nil {
		return "character:" + r.CharacterID.String()
	}
	if r.VoiceID != "" {
		return "voice:" + r.VoiceID
	}
	return ""
}

type Clip struct {
	ID         uuid.UUID
	OwnerID    uuid.UUID
	Hash       string
	FileID     uuid.UUID
	Subject    string
	VoiceID    string
	Text       string
	DurationMs int64
	Size       int64
	CreatedAt  time.Time
}

const (
	maxSubject   = 200
	clipTextKeep = 200
)

func CleanSubject(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > maxSubject {
		return "", invalid("subject is longer than %d bytes", maxSubject)
	}
	for _, r := range raw {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_/:.", r)) {
			return "", invalid("subject may contain only letters, digits and - _ / : .")
		}
	}
	return raw, nil
}

func ClipText(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= clipTextKeep {
		return text
	}
	return string([]rune(text)[:clipTextKeep-1]) + "…"
}

func ClipHash(voice Voice, params Params, text string) string {
	sum := sha256.New()
	fmt.Fprintf(sum, "v1\x00%s\x00%s\x00%d\x00%s\x00%.3f\x00%.3f\x00%.3f\x00%.3f\x00%s",
		voice.ID, voice.SHA256, voice.Speaker, voice.Phonemes, params.Speed, params.Pitch, params.Pause, params.Expressiveness, text)
	return hex.EncodeToString(sum.Sum(nil))
}

func ClipName(text string) string {
	short := ClipText(text)
	if r := []rune(short); len(r) > 80 {
		short = string(r[:79]) + "…"
	}
	return "Озвучка: " + short
}
