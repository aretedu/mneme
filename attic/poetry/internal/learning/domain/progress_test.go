package domain

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

var now = time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

func TestPipelineSkipsImagesWithoutAssociationsAndChainForFirstStanza(t *testing.T) {
	first := Stanza{Index: 0, Key: "a"}
	p := NewProgress(uuid.NewV7(), uuid.NewV7(), "a")

	var stages []Stage
	for !p.Learned() {
		stages = append(stages, p.Stage)
		require.NoError(t, p.Answer(GradeGood, first, now))
	}

	require.Equal(t, []Stage{StageRead, StageFade1, StageFade2, StageLetters, StageRecall}, stages)
	require.Equal(t, 1, p.IntervalDays)
	require.Equal(t, now.AddDate(0, 0, 1), *p.DueAt)
}

func TestPipelineIncludesImagesAndChainWhenTheyApply(t *testing.T) {
	s := Stanza{Index: 2, Key: "b", HasImages: true}
	p := NewProgress(uuid.NewV7(), uuid.NewV7(), "b")

	var stages []Stage
	for !p.Learned() {
		stages = append(stages, p.Stage)
		require.NoError(t, p.Answer(GradeGood, s, now))
	}

	require.Equal(t, []Stage{StageRead, StageFade1, StageFade2, StageLetters, StageImages, StageRecall, StageChain}, stages)
}

func TestAgainHardEasyInLearning(t *testing.T) {
	s := Stanza{Index: 1, Key: "c"}
	p := NewProgress(uuid.NewV7(), uuid.NewV7(), "c")
	require.NoError(t, p.Answer(GradeAgain, s, now))
	require.Equal(t, StageRead, p.Stage)
	require.NoError(t, p.Answer(GradeEasy, s, now))
	require.Equal(t, StageFade2, p.Stage)
	require.NoError(t, p.Answer(GradeHard, s, now))
	require.Equal(t, StageFade2, p.Stage)
	require.NoError(t, p.Answer(GradeEasy, s, now))
	require.Equal(t, StageRecall, p.Stage)
	require.NoError(t, p.Answer(GradeAgain, s, now))
	require.Equal(t, StageLetters, p.Stage)
	require.Error(t, p.Answer(Grade(9), s, now))
}

func TestReviewSchedulesAndLapsesBackToLetters(t *testing.T) {
	s := Stanza{Index: 0, Key: "d"}
	p := NewProgress(uuid.NewV7(), uuid.NewV7(), "d")
	p.Stage, p.Repetitions, p.IntervalDays = StageLearned, 1, 1
	require.NoError(t, p.Answer(GradeGood, s, now))
	require.Equal(t, 6, p.IntervalDays)
	require.NoError(t, p.Answer(GradeGood, s, now))
	require.Equal(t, 15, p.IntervalDays)
	require.NoError(t, p.Answer(GradeAgain, s, now))
	require.Equal(t, StageLetters, p.Stage)
	require.Equal(t, 1, p.Lapses)
	require.Nil(t, p.DueAt)
	require.InDelta(t, 2.3, p.Ease, 1e-9)
}

func TestNextPrefersDueReviewsThenFirstUnlearned(t *testing.T) {
	stanzas := []Stanza{{Index: 0, Key: "a"}, {Index: 1, Key: "b"}, {Index: 2, Key: "a"}, {Index: 3, Key: "c"}}
	past, future := now.Add(-time.Hour), now.Add(48*time.Hour)
	progress := map[string]Progress{
		"a": {StanzaKey: "a", Stage: StageLearned, DueAt: &future},
		"b": {StanzaKey: "b", Stage: StageChain},
	}
	step, _ := Next(stanzas, progress, now)
	require.Equal(t, "chain", step.Mode)
	require.Equal(t, []int{0, 1}, step.Stanzas)

	progress["b"] = Progress{StanzaKey: "b", Stage: StageLearned, DueAt: &future}
	step, _ = Next(stanzas, progress, now)
	require.Equal(t, 3, step.Stanza.Index)
	require.Equal(t, "read", step.Mode)

	progress["c"] = Progress{StanzaKey: "c", Stage: StageLearned, DueAt: &past}
	step, _ = Next(stanzas, progress, now)
	require.Equal(t, ModeReview, step.Mode)
	require.Equal(t, 3, step.Stanza.Index)

	progress["c"] = Progress{StanzaKey: "c", Stage: StageLearned, DueAt: &future}
	step, next := Next(stanzas, progress, now)
	require.Nil(t, step)
	require.Equal(t, future, *next)
}

func TestNextNormalizesStageThatNoLongerApplies(t *testing.T) {
	stanzas := []Stanza{{Index: 0, Key: "a"}}
	step, _ := Next(stanzas, map[string]Progress{"a": {StanzaKey: "a", Stage: StageImages}}, now)
	require.Equal(t, "recall", step.Mode)
}
