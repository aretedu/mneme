package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	TitleMax     = 80
	titleDerived = 48
)

func squash(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsPrint(r)
	}), " ")
}

func TitleFrom(text string) string {
	t := squash(text)
	if utf8.RuneCountInString(t) <= titleDerived {
		return t
	}

	runes := []rune(t)[:titleDerived]
	cut := string(runes)

	if i := strings.LastIndex(cut, " "); i >= titleDerived/2 {
		cut = cut[:i]
	}

	return strings.TrimRight(cut, " ,.;:-—") + "…"
}

func CleanTitle(title string) (string, error) {
	t := squash(title)

	switch {
	case !utf8.ValidString(title):
		return "", &ValidationError{Message: "the title is not valid text"}
	case t == "":
		return "", &ValidationError{Message: "write a title"}
	case utf8.RuneCountInString(t) > TitleMax:
		return "", &ValidationError{Message: "the title is longer than 80 characters"}
	}

	return t, nil
}
