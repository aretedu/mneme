package eval

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
)

type GateCase struct {
	ID        string   `json:"id"`
	Message   string   `json:"message"`
	Facts     []string `json:"facts,omitempty"`
	Evidence  []string `json:"evidence,omitempty"`
	Reply     string   `json:"reply"`
	NeedFacts bool     `json:"need_facts"`
	Pass      bool     `json:"pass"`
	Fails     string   `json:"fails,omitempty"`
}

type Gater interface {
	Gate(context.Context, usecase.GateInput) (domain.GateVerdict, error)
}

type GateOutcome struct {
	Case    GateCase           `json:"case"`
	Passed  bool               `json:"passed"`
	Reason  string             `json:"reason"`
	Verdict domain.GateVerdict `json:"verdict"`
}

type GateReport struct {
	Cases       int           `json:"cases"`
	Accuracy    float64       `json:"accuracy"`
	FalsePass   []GateOutcome `json:"false_pass"`
	FalseReject []GateOutcome `json:"false_reject"`
	RejectRate  float64       `json:"good_reject_rate"`
}

func LoadGate(path string) ([]GateCase, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var out []GateCase
	seen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)

	for line := 1; sc.Scan(); line++ {
		row := strings.TrimSpace(sc.Text())
		if row == "" {
			continue
		}

		var c GateCase
		dec := json.NewDecoder(strings.NewReader(row))
		dec.DisallowUnknownFields()

		if err := dec.Decode(&c); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		switch {
		case c.ID == "" || seen[c.ID]:
			return nil, fmt.Errorf("line %d: missing or duplicate id %q", line, c.ID)
		case strings.TrimSpace(c.Message) == "" || strings.TrimSpace(c.Reply) == "":
			return nil, fmt.Errorf("line %d: message and reply are required", line)
		case c.Pass == (c.Fails != ""):
			return nil, fmt.Errorf("line %d: a failing case names what fails, a passing one does not", line)
		}

		seen[c.ID] = true
		out = append(out, c)
	}

	return out, sc.Err()
}

func RunGate(ctx context.Context, g Gater, t domain.Thresholds, cases []GateCase, workers int) ([]GateOutcome, error) {
	out := make([]GateOutcome, len(cases))
	errs := make([]error, len(cases))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for range max(workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for i := range jobs {
				c := cases[i]

				v, err := g.Gate(ctx, usecase.GateInput{
					Message: c.Message, Facts: c.Facts, Evidence: c.Evidence,
					Reply: c.Reply,
				})
				if err != nil {
					errs[i] = fmt.Errorf("%s: %w", c.ID, err)
					continue
				}

				ok, why := t.Passes(v, c.NeedFacts)
				out[i] = GateOutcome{Case: c, Passed: ok, Reason: why, Verdict: v}
			}
		}()
	}

	for i := range cases {
		jobs <- i
	}

	close(jobs)
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

func ScoreGate(outcomes []GateOutcome) GateReport {
	r := GateReport{Cases: len(outcomes)}
	right, good := 0, 0

	for _, o := range outcomes {
		if o.Case.Pass {
			good++
		}

		switch {
		case o.Passed == o.Case.Pass:
			right++
		case o.Passed:
			r.FalsePass = append(r.FalsePass, o)
		default:
			r.FalseReject = append(r.FalseReject, o)
		}
	}

	r.Accuracy = ratio(right, len(outcomes))
	r.RejectRate = ratio(len(r.FalseReject), good)

	return r
}
