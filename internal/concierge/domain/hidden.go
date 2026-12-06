package domain

import "strings"

const InjectedByHiddenText = "hidden_text"

func invisible(r rune) bool {
	switch {
	case r >= 0xE0000 && r <= 0xE007F:
		return true
	case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return true
	case r == 0x200B, r == 0x2060, r == 0xFEFF, r == 0x00AD:
		return true
	}
	return false
}

func Unhide(s string) (string, bool) {
	if strings.IndexFunc(s, invisible) < 0 {
		return s, false
	}
	return strings.Map(func(r rune) rune {
		if invisible(r) {
			return -1
		}
		return r
	}, s), true
}
