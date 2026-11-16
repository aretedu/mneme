package domain_test

import (
	"testing"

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

func TestBundle(t *testing.T) {
	b, err := domain.Bundle{}.Normalize()
	require.NoError(t, err)
	require.Equal(t, []domain.Side{domain.Front, domain.Back}, b.Sides)

	_, err = domain.Bundle{Sides: []domain.Side{domain.Front, domain.Front}}.Normalize()
	require.ErrorIs(t, err, domain.ErrInvalid)
	_, err = domain.Bundle{Sides: []domain.Side{"top"}}.Normalize()
	require.ErrorIs(t, err, domain.ErrInvalid)
}
