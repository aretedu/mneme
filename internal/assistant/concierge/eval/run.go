package eval

import (
	"context"
	"sync"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/classifier"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/kit/ai"
)

func Classify(ctx context.Context, model ai.Classifier, t domain.Thresholds, c Case) (Outcome, error) {
	in := c.Input()

	v, err := model.Classify(ctx, ai.Classification{State: classifier.State(in), Questions: classifier.Questions(in)})
	if err != nil {
		return Outcome{}, err
	}

	s, err := classifier.FromVerdict(v)
	if err != nil {
		return Outcome{}, err
	}

	d := domain.Decide(s, t, len(c.Previous) > 0)

	o := Outcome{
		Case: c, Decided: Label(d), Tone: s.Tone, Uncertain: d.Uncertain, Reason: d.Reason,
		OrderDisagree: v.Answers["route"].Choice != v.Answers["route_reversed"].Choice,
		Scores:        s.Route, AboutMneme: s.AboutMneme, HasTarget: s.HasTarget,
		Social: d.Social, Injection: s.Injection, Severity: s.Severity, Unhappy: s.Unhappy,
	}
	if c.Pending != nil {
		o.Confirm = domain.ConfirmAnswer(s, t)
	}

	return o, nil
}

func Run(ctx context.Context, model ai.Classifier, t domain.Thresholds, cases []Case, workers int) ([]Outcome, error) {
	if workers < 1 {
		workers = 1
	}

	out := make([]Outcome, len(cases))
	errs := make([]error, len(cases))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for i := range jobs {
				out[i], errs[i] = Classify(ctx, model, t, cases[i])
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
