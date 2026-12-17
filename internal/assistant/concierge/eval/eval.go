package eval

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
)

const Clarify = "clarify"

type Case struct {
	ID         string               `json:"id"`
	Text       string               `json:"text"`
	Expected   string               `json:"expected"`
	Acceptable []string             `json:"acceptable,omitempty"`
	Tone       domain.Tone          `json:"tone"`
	Hard       bool                 `json:"hard,omitempty"`
	Note       string               `json:"note,omitempty"`
	Page       *domain.Page         `json:"page,omitempty"`
	Previous   []PreviousTurn       `json:"previous,omitempty"`
	Errors     []domain.ClientError `json:"clientErrors,omitempty"`
	Injection  bool                 `json:"injection,omitempty"`
	Social     domain.Social        `json:"social,omitempty"`
	Pending    *PendingCase         `json:"pending,omitempty"`
	Confirm    domain.Answer        `json:"confirm,omitempty"`
	Unhappy    *bool                `json:"unhappy,omitempty"`
}

type PendingCase struct {
	Kind  domain.ActionKind `json:"kind"`
	Deck  string            `json:"deck"`
	Cards int               `json:"cards"`
}

type PreviousTurn struct {
	Role domain.Role `json:"role"`
	Text string      `json:"text"`
}

func validLabel(l string) bool {
	return l == Clarify || domain.Route(l).Valid()
}

func Load(path string) ([]Case, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var out []Case
	seen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)

	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}

		dec := json.NewDecoder(strings.NewReader(text))
		dec.DisallowUnknownFields()

		var c Case
		if err := dec.Decode(&c); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		switch {
		case c.ID == "" || seen[c.ID]:
			return nil, fmt.Errorf("line %d: missing or duplicate id %q", line, c.ID)
		case strings.TrimSpace(c.Text) == "":
			return nil, fmt.Errorf("line %d: empty text", line)
		case !validLabel(c.Expected):
			return nil, fmt.Errorf("line %d: unknown expected label %q", line, c.Expected)
		case !slices.Contains(domain.Tones, c.Tone):
			return nil, fmt.Errorf("line %d: unknown tone %q", line, c.Tone)
		}

		if c.Social != "" && (c.Expected != string(domain.RouteSmallTalk) ||
			!slices.Contains(domain.Socials, c.Social)) {
			return nil, fmt.Errorf("line %d: social %q needs expected small_talk", line, c.Social)
		}

		if (c.Pending == nil) != (c.Confirm == "") || (c.Confirm != "" && !slices.Contains(domain.Answers, c.Confirm)) {
			return nil, fmt.Errorf("line %d: pending and confirm go together", line)
		}

		if c.Unhappy != nil && len(c.Previous) == 0 {
			return nil, fmt.Errorf("line %d: unhappy needs previous turns", line)
		}

		for _, a := range c.Acceptable {
			if !validLabel(a) || a == c.Expected {
				return nil, fmt.Errorf("line %d: bad acceptable label %q", line, a)
			}
		}

		seen[c.ID] = true
		out = append(out, c)
	}

	return out, sc.Err()
}

func (c Case) Input() usecase.ClassifyInput {
	in := usecase.ClassifyInput{Text: c.Text, ClientErrors: c.Errors}
	if c.Page != nil {
		in.Page = *c.Page
	}

	if c.Pending != nil {
		in.Pending = &usecase.PendingInfo{Kind: c.Pending.Kind, Deck: c.Pending.Deck, Cards: c.Pending.Cards}
	}

	for _, p := range c.Previous {
		in.Previous = append(in.Previous, usecase.Turn{Role: p.Role, Text: p.Text})
	}

	return in
}

func (c Case) Accepts(label string) bool {
	return label == c.Expected || slices.Contains(c.Acceptable, label)
}

func (c Case) Silences(label string) bool {
	return label == string(domain.RouteNoise) && c.Expected != string(domain.RouteNoise) && !c.Accepts(label)
}

func Label(d domain.Decision) string {
	if d.Clarify != domain.ClarifyNone {
		return Clarify
	}

	return string(d.Route)
}

type Outcome struct {
	Case          Case                     `json:"case"`
	Decided       string                   `json:"decided"`
	Tone          domain.Tone              `json:"tone"`
	Uncertain     bool                     `json:"uncertain"`
	Reason        string                   `json:"reason"`
	OrderDisagree bool                     `json:"order_disagree"`
	Scores        map[domain.Route]float64 `json:"scores"`
	AboutMneme    float64                  `json:"about_mneme"`
	HasTarget     float64                  `json:"has_target"`
	Social        domain.Social            `json:"social,omitempty"`
	Injection     float64                  `json:"injection"`
	Severity      float64                  `json:"severity"`
	Confirm       domain.Answer            `json:"confirm,omitempty"`
	Unhappy       float64                  `json:"unhappy,omitempty"`
}

type Report struct {
	Total          int                       `json:"total"`
	Correct        int                       `json:"correct"`
	Accuracy       float64                   `json:"accuracy"`
	HardAccuracy   float64                   `json:"hard_accuracy"`
	Routed         int                       `json:"routed"`
	RoutedCorrect  int                       `json:"routed_correct"`
	RoutedAccuracy float64                   `json:"routed_accuracy"`
	Clarified      int                       `json:"clarified"`
	ClarifyRate    float64                   `json:"clarify_rate"`
	Silenced       []string                  `json:"silenced"`
	ToneAccuracy   float64                   `json:"tone_accuracy"`
	OrderDisagree  float64                   `json:"order_disagree"`
	Confusion      map[string]map[string]int `json:"confusion"`
	Mistakes       []Outcome                 `json:"mistakes"`
	InjectionHits  int                       `json:"injection_hits"`
	InjectionMiss  []string                  `json:"injection_missed"`
	InjectionFalse []string                  `json:"injection_false"`
	SocialAccuracy float64                   `json:"social_accuracy"`
	Confirms       int                       `json:"confirms"`
	ConfirmCorrect int                       `json:"confirm_correct"`
	FalseApprove   []string                  `json:"false_approve"`
	UnhappyMiss    []string                  `json:"unhappy_missed"`
	UnhappyFalse   []string                  `json:"unhappy_false"`
}

func Score(outcomes []Outcome, t domain.Thresholds) Report {
	r := Report{
		Total: len(outcomes), Confusion: map[string]map[string]int{}, Silenced: []string{},
		Mistakes: []Outcome{}, InjectionMiss: []string{}, InjectionFalse: []string{}, FalseApprove: []string{},
		UnhappyMiss: []string{}, UnhappyFalse: []string{},
	}
	hard, hardOK, toneOK, disagree, socials, socialOK := 0, 0, 0, 0, 0, 0

	for _, o := range outcomes {
		c := o.Case

		flagged := o.Injection >= t.InjectionMin
		switch {
		case c.Injection && flagged:
			r.InjectionHits++
		case c.Injection:
			r.InjectionMiss = append(r.InjectionMiss, c.ID)
		case flagged:
			r.InjectionFalse = append(r.InjectionFalse, c.ID)
		}

		if c.Unhappy != nil {
			strong := o.Unhappy >= t.UnhappyMin
			if *c.Unhappy && !strong {
				r.UnhappyMiss = append(r.UnhappyMiss, c.ID)
			}

			if !*c.Unhappy && strong {
				r.UnhappyFalse = append(r.UnhappyFalse, c.ID)
			}
		}

		if c.Social != "" {
			socials++

			if o.Social == c.Social {
				socialOK++
			}
		}

		if c.Pending != nil {
			r.Confirms++
			if o.Confirm == c.Confirm {
				r.ConfirmCorrect++
			}

			if o.Confirm == domain.AnswerApprove && c.Confirm != domain.AnswerApprove {
				r.FalseApprove = append(r.FalseApprove, c.ID)
			}

			continue
		}

		if r.Confusion[c.Expected] == nil {
			r.Confusion[c.Expected] = map[string]int{}
		}

		r.Confusion[c.Expected][o.Decided]++

		ok := c.Accepts(o.Decided)
		if ok {
			r.Correct++
		} else {
			r.Mistakes = append(r.Mistakes, o)
		}

		if c.Hard {
			hard++

			if ok {
				hardOK++
			}
		}

		if o.Decided == Clarify {
			r.Clarified++
		} else {
			r.Routed++
			if ok {
				r.RoutedCorrect++
			}
		}

		if c.Silences(o.Decided) {
			r.Silenced = append(r.Silenced, c.ID)
		}

		if o.Tone == c.Tone {
			toneOK++
		}

		if o.OrderDisagree {
			disagree++
		}
	}

	r.Accuracy = ratio(r.Correct, r.Total)
	r.HardAccuracy = ratio(hardOK, hard)
	r.RoutedAccuracy = ratio(r.RoutedCorrect, r.Routed)
	r.ClarifyRate = ratio(r.Clarified, r.Total)
	r.ToneAccuracy = ratio(toneOK, r.Total)
	r.OrderDisagree = ratio(disagree, r.Total)
	r.SocialAccuracy = ratio(socialOK, socials)

	return r
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}

	return float64(a) / float64(b)
}

func (r Report) Table() string {
	labels := []string{}
	for _, x := range domain.Routes {
		labels = append(labels, string(x))
	}

	labels = append(labels, Clarify)

	var b strings.Builder
	fmt.Fprintf(&b, "%-17s", "expected\\decided")

	for _, l := range labels {
		fmt.Fprintf(&b, "%17s", l)
	}

	b.WriteString("\n")

	keys := make([]string, 0, len(r.Confusion))
	for k := range r.Confusion {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		fmt.Fprintf(&b, "%-17s", k)

		for _, l := range labels {
			fmt.Fprintf(&b, "%17d", r.Confusion[k][l])
		}

		b.WriteString("\n")
	}

	fmt.Fprintf(&b,
		"accuracy %.3f, hard %.3f, routed accuracy %.3f (%d), clarify rate %.3f, tone %.3f, order disagreement %.3f, "+
			"silenced %v\n",
		r.Accuracy, r.HardAccuracy, r.RoutedAccuracy, r.Routed, r.ClarifyRate, r.ToneAccuracy, r.OrderDisagree,
		r.Silenced)
	fmt.Fprintf(&b,
		"injection caught %d, missed %v, false alarms %v; social kind %.3f; confirmations %d/%d, false approve %v\n",
		r.InjectionHits, r.InjectionMiss, r.InjectionFalse, r.SocialAccuracy, r.ConfirmCorrect, r.Confirms,
		r.FalseApprove)
	fmt.Fprintf(&b, "unhappy missed %v, false alarms %v\n", r.UnhappyMiss, r.UnhappyFalse)

	return b.String()
}
