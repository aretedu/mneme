package textguard

import (
	"regexp"
	"strings"
)

var link = regexp.MustCompile(`(?i)(?:\b(?:https?|ftp|data|javascript|file):|\bwww\.|//)[^\s"'<>«»\x60]+`)

func Links(s string) []string {
	found := link.FindAllString(s, -1)

	out := make([]string, 0, len(found))
	for _, l := range found {
		l = strings.TrimRight(l, ".,;:!?)]}…")
		if l != "" {
			out = append(out, strings.ToLower(l))
		}
	}

	return out
}
