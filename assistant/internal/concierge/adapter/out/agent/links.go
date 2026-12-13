package agent

import (
	"encoding/json"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
	"github.com/aretedu/mneme-assistant/internal/textguard"
)

func userLinks(message string, history []usecase.Turn) map[string]bool {
	allowed := map[string]bool{}
	add := func(s string) {
		for _, l := range textguard.Links(s) {
			allowed[l] = true
		}
	}
	add(message)

	for _, t := range history {
		if t.Role == domain.RoleUser {
			add(t.Text)
		}
	}

	return allowed
}

func strangers(input json.RawMessage, allowed map[string]bool) []string {
	var v any
	if err := json.Unmarshal(input, &v); err != nil {
		return nil
	}

	var (
		out  []string
		walk func(any)
	)
	walk = func(x any) {
		switch t := x.(type) {
		case string:
			for _, l := range textguard.Links(t) {
				if !allowed[l] {
					out = append(out, l)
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

	return out
}
