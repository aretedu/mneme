package domain_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
)

func TestTitleFromShortTextIsTheText(t *testing.T) {
	require.Equal(t, "створи набір з птахів", domain.TitleFrom("  створи набір\n з\tптахів "))
}

func TestTitleFromLongTextCutsAtAWord(t *testing.T) {
	title := domain.TitleFrom("додай до набору «Англійська» десять нових карток про погоду, сезони та одяг")
	require.Equal(t, "додай до набору «Англійська» десять нових…", title)
	require.LessOrEqual(t, utf8.RuneCountInString(title), 49)
}

func TestTitleFromOneLongWordIsCut(t *testing.T) {
	title := domain.TitleFrom(strings.Repeat("а", 100))
	require.Equal(t, strings.Repeat("а", 48)+"…", title)
}

func TestCleanTitle(t *testing.T) {
	got, err := domain.CleanTitle("  Птахи \n Європи ")
	require.NoError(t, err)
	require.Equal(t, "Птахи Європи", got)

	for _, bad := range []string{"", "   ", strings.Repeat("я", 81), "\xff"} {
		_, err := domain.CleanTitle(bad)

		var v *domain.ValidationError
		require.ErrorAs(t, err, &v, bad)
	}
}
