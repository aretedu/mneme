package domain_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/lessons/domain"
)

func TestScriptDefaults(t *testing.T) {
	s, err := domain.Script{Title: "  Урок   1 "}.Normalize(300)

	require.NoError(t, err)
	require.Equal(t, "Урок 1", s.Title)
	require.Equal(t, domain.OrderDeck, s.Order)
	require.Equal(t, 300, s.Limit)
	require.Equal(t, 1, s.Repeat)
	require.Equal(t, domain.DefaultSteps()[0].Say, s.Steps[0].Say)

	for _, step := range s.Steps {
		require.Equal(t, 1, step.Repeat)
	}
}

func TestScriptLimitIsCapped(t *testing.T) {
	s, err := domain.Script{Limit: 9999, Steps: []domain.Step{{Say: domain.Back}}}.Normalize(300)

	require.NoError(t, err)
	require.Equal(t, 300, s.Limit)
}

func TestScriptRejects(t *testing.T) {
	tests := map[string]domain.Script{
		"order":        {Order: "random"},
		"repeat":       {Repeat: 6},
		"gap":          {Gap: 11},
		"say and wait": {Steps: []domain.Step{{Say: domain.Front, Pause: 1}}},
		"say what":     {Steps: []domain.Step{{Say: "middle"}}},
		"zero pause":   {Steps: []domain.Step{{Say: domain.Front}, {}}},
		"no speech":    {Steps: []domain.Step{{Pause: 1}}},
		"step repeat":  {Steps: []domain.Step{{Say: domain.Front, Repeat: 4}}},
		"many steps":   {Steps: make([]domain.Step, domain.MaxSteps+1)},
		"negative":     {Limit: -1},
	}
	for name, script := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := script.Normalize(300)

			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestScriptCardsMustBeDistinct(t *testing.T) {
	id := uuid.NewV7()
	_, err := domain.Script{Cards: []uuid.UUID{id, id}}.Normalize(10)
	require.ErrorIs(t, err, domain.ErrInvalid)
	_, err = domain.Script{Cards: []uuid.UUID{uuid.Nil()}}.Normalize(10)
	require.ErrorIs(t, err, domain.ErrInvalid)
	_, err = domain.Script{Cards: []uuid.UUID{uuid.NewV7(), uuid.NewV7()}}.Normalize(1)
	require.ErrorIs(t, err, domain.ErrInvalid)
	got, err := domain.Script{Cards: []uuid.UUID{id}}.Normalize(10)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{id}, got.Cards)
}

func TestLessonCardLabelIsShortened(t *testing.T) {
	long := strings.Repeat("я", domain.MaxCardLabel+10)
	card := domain.NewLessonCard(uuid.NewV7(), "  a\n  b  ")
	require.Equal(t, "a b", card.Front)
	require.Len(t, []rune(domain.NewLessonCard(uuid.NewV7(), long).Front), domain.MaxCardLabel)
}
