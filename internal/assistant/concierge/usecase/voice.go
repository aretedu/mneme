package usecase

import (
	"time"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
)

type voice struct {
	message string
	seed    string
	tone    domain.Tone
	recent  []string
	did     []string
	social  bool
	hour    int
}

func (v voice) earlierActions() []string {
	var out []string

	for _, did := range v.did {
		out = append(out, "Раніше в цій розмові асистент зробив: "+did)
	}

	return out
}

func earlierActions(recent []domain.Message) []string {
	var out []string

	for _, m := range recent {
		if m.Role == domain.RoleAssistant && m.Actions != "" {
			out = append(out, m.Actions)
		}
	}

	return out
}

func (v voice) reseed(seed string) voice {
	v.seed = seed
	return v
}

func localHour(now time.Time, zone string) int {
	if zone == "" || len(zone) > 64 {
		return -1
	}

	loc, err := time.LoadLocation(zone)
	if err != nil {
		return -1
	}

	return now.In(loc).Hour()
}

func period(hour int) string {
	switch {
	case hour < 0:
		return ""
	case hour >= 5 && hour < 12:
		return "morning"
	case hour >= 18 && hour < 23:
		return "evening"
	case hour >= 23 || hour < 5:
		return "night"
	}

	return ""
}

func (s *Service) say(v voice, key string, vars replies.Vars) string {
	chosen := key
	switch {
	case v.tone.Heated() && s.book.Has(key+".heated"):
		chosen = key + ".heated"
	case s.book.Has(key+".again") && s.saidBefore(v, key, vars) && s.book.Fresh(key+".again", vars, v.recent):
		chosen = key + ".again"
	case period(v.hour) != "" && s.book.Has(key+"."+period(v.hour)):
		chosen = key + "." + period(v.hour)
	}

	return s.book.Pick(chosen, v.seed, vars, v.recent)
}

func (s *Service) saidBefore(v voice, key string, vars replies.Vars) bool {
	for _, text := range v.recent {
		for _, k := range []string{key, key + ".morning", key + ".evening", key + ".night", key + ".heated", key +
			".again"} {
			if s.book.Has(k) && s.book.Said(k, vars, text) {
				return true
			}
		}
	}

	return false
}

func assistantTexts(ms []domain.Message) []string {
	out := []string{}

	for _, m := range ms {
		if m.Role == domain.RoleAssistant {
			out = append(out, m.Text)
		}
	}

	return out
}
