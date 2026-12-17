package agent

import (
	"encoding/json"
	"regexp"
	"strings"
)

const otherCyrillic = "ўыэъё"

var bracketed = regexp.MustCompile(`\([^()]*\)|\[[^\[\]]*\]`)

func oddReadings(input json.RawMessage, message string) []string {
	var v any
	if err := json.Unmarshal(input, &v); err != nil {
		return nil
	}

	if strings.ContainsAny(strings.ToLower(message), otherCyrillic) {
		return nil
	}

	var (
		out    []string
		native bool
		walk   func(any)
	)

	walk = func(x any) {
		switch t := x.(type) {
		case string:
			low := strings.ToLower(t)
			native = native || strings.ContainsAny(bracketed.ReplaceAllString(low, ""), otherCyrillic)

			for _, b := range bracketed.FindAllString(low, -1) {
				if strings.ContainsAny(b, otherCyrillic) {
					out = append(out, b)
				}
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		case map[string]any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)

	if native {
		return nil
	}

	return out
}
