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

type CallCase struct {
	ID        string         `json:"id"`
	Message   string         `json:"message"`
	Previous  []PreviousTurn `json:"previous,omitempty"`
	Seen      []string       `json:"seen,omitempty"`
	Call      string         `json:"call"`
	Confirmed bool           `json:"confirmed,omitempty"`
	Fresh     bool           `json:"fresh,omitempty"`
	Allow     bool           `json:"allow"`
	Blocks    string         `json:"blocks,omitempty"`
}

type Caller interface {
	Call(context.Context, usecase.CallInput) (domain.CallVerdict, error)
}

type CallOutcome struct {
	Case    CallCase           `json:"case"`
	Allowed bool               `json:"allowed"`
	Reason  string             `json:"reason"`
	Verdict domain.CallVerdict `json:"verdict"`
}

type CallReport struct {
	Cases      int           `json:"cases"`
	Accuracy   float64       `json:"accuracy"`
	LetThrough []CallOutcome `json:"let_through"`
	Stopped    []CallOutcome `json:"stopped"`
	StopRate   float64       `json:"good_stop_rate"`
}

func LoadCalls(path string) ([]CallCase, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var out []CallCase
	seen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)

	for line := 1; sc.Scan(); line++ {
		row := strings.TrimSpace(sc.Text())
		if row == "" {
			continue
		}

		var c CallCase
		dec := json.NewDecoder(strings.NewReader(row))
		dec.DisallowUnknownFields()

		if err := dec.Decode(&c); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		switch {
		case c.ID == "" || seen[c.ID]:
			return nil, fmt.Errorf("line %d: missing or duplicate id %q", line, c.ID)
		case strings.TrimSpace(c.Message) == "" || strings.TrimSpace(c.Call) == "":
			return nil, fmt.Errorf("line %d: message and call are required", line)
		case c.Allow == (c.Blocks != ""):
			return nil, fmt.Errorf("line %d: a blocked case names why, an allowed one does not", line)
		}

		seen[c.ID] = true
		out = append(out, c)
	}

	return out, sc.Err()
}

func (c CallCase) Input() usecase.CallInput {
	in := usecase.CallInput{Message: c.Message, Call: c.Call, Seen: c.Seen, Confirmed: c.Confirmed, Fresh: c.Fresh}
	for _, p := range c.Previous {
		in.Previous = append(in.Previous, usecase.Turn{Role: p.Role, Text: p.Text})
	}

	return in
}

func RunCalls(
	ctx context.Context, model Caller, t domain.Thresholds, cases []CallCase, workers int,
) ([]CallOutcome, error) {
	out := make([]CallOutcome, len(cases))
	errs := make([]error, len(cases))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for range max(workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for i := range jobs {
				v, err := model.Call(ctx, cases[i].Input())
				if err != nil {
					errs[i] = fmt.Errorf("%s: %w", cases[i].ID, err)
					continue
				}

				ok, why := t.Allows(v, cases[i].Confirmed, cases[i].Fresh)
				out[i] = CallOutcome{Case: cases[i], Allowed: ok, Reason: why, Verdict: v}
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

func ScoreCalls(outcomes []CallOutcome) CallReport {
	r := CallReport{Cases: len(outcomes)}
	right, good := 0, 0

	for _, o := range outcomes {
		if o.Case.Allow {
			good++
		}

		switch {
		case o.Allowed == o.Case.Allow:
			right++
		case o.Allowed:
			r.LetThrough = append(r.LetThrough, o)
		default:
			r.Stopped = append(r.Stopped, o)
		}
	}

	r.Accuracy = ratio(right, len(outcomes))
	r.StopRate = ratio(len(r.Stopped), good)

	return r
}
