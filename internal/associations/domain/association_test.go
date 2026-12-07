package domain

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/verse"
)

var now = time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

func drawing() Drawing {
	return Drawing{Width: 320, Height: 200, Strokes: []Stroke{{Color: "#112233", Width: 4, Points: []int{0, 0, 10, 10, 320, 200}}}}
}

func lines(text string) []verse.Line {
	return verse.Parse(text).Lines
}

func TestNewValidatesRangeAndDrawing(t *testing.T) {
	ls := lines("раз\nдва\n\nтри")
	a, err := New(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), ls, 1, 2, drawing(), now)
	require.NoError(t, err)
	require.Equal(t, "два\nтри", a.Anchor)
	require.Equal(t, DefaultBackground, a.Drawing.Background)

	_, err = New(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), ls, 2, 3, drawing(), now)
	require.ErrorIs(t, err, ErrInvalid)

	empty := drawing()
	empty.Strokes = nil
	_, err = New(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), ls, 0, 0, empty, now)
	require.ErrorIs(t, err, ErrInvalid)
}

func TestDrawingValidation(t *testing.T) {
	cases := map[string]func(d *Drawing){
		"small":   func(d *Drawing) { d.Width = 10 },
		"color":   func(d *Drawing) { d.Strokes[0].Color = "red" },
		"width":   func(d *Drawing) { d.Strokes[0].Width = 0 },
		"odd":     func(d *Drawing) { d.Strokes[0].Points = []int{1, 2, 3} },
		"outside": func(d *Drawing) { d.Strokes[0].Points = []int{1, 201} },
		"bg":      func(d *Drawing) { d.Background = "white" },
	}
	for name, mutate := range cases {
		d := drawing()
		mutate(&d)
		require.ErrorIs(t, d.Validate(), ErrInvalid, name)
	}

	d := drawing()
	d.Strokes[0].Color = " #AABBCC "
	require.NoError(t, d.Validate())
	require.Equal(t, "#aabbcc", d.Strokes[0].Color)
}

func TestReanchorFollowsMovedLinesAndDetaches(t *testing.T) {
	ls := lines("перший\nдругий\nтретій")
	a, err := New(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), ls, 1, 1, drawing(), now)
	require.NoError(t, err)

	later := now.Add(time.Minute)
	require.True(t, a.Reanchor(lines("нове\n\nперший\nДругий!\nтретій"), later))
	require.Equal(t, 2, a.LineStart)
	require.False(t, a.Detached)

	require.False(t, a.Reanchor(lines("нове\n\nперший\nдругий\nтретій"), later))

	require.True(t, a.Reanchor(lines("інше"), later))
	require.True(t, a.Detached)
	require.Equal(t, 0, a.LineStart)
	require.Equal(t, 0, a.LineEnd)

	require.True(t, a.Reanchor(lines(strings.Join([]string{"а", "другий", "б"}, "\n")), later))
	require.False(t, a.Detached)
	require.Equal(t, 1, a.LineStart)
}

func TestReanchorPicksNearestDuplicate(t *testing.T) {
	ls := lines("приспів\nа\nб\nприспів")
	a, err := New(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), ls, 3, 3, drawing(), now)
	require.NoError(t, err)
	a.Reanchor(lines("приспів\nа\nб\nв\nприспів"), now)
	require.Equal(t, 4, a.LineStart)
}
