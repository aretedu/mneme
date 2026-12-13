package aitest

import (
	"context"
	"errors"
	"sync"

	"github.com/aretedu/mneme-kit/ai"
)

type Classifier struct {
	mu       sync.Mutex
	Respond  func(c ai.Classification) (ai.Verdict, error)
	Received []ai.Classification
}

var _ ai.Classifier = (*Classifier)(nil)

func (f *Classifier) Classify(_ context.Context, c ai.Classification) (ai.Verdict, error) {
	f.mu.Lock()
	f.Received = append(f.Received, c)
	f.mu.Unlock()

	if f.Respond == nil {
		return ai.Verdict{}, errors.New("aitest: classifier has no response")
	}

	return f.Respond(c)
}

type Step struct {
	Text  string
	Calls []ai.ToolCall
	Stop  ai.StopReason
	Err   error
}

type Agent struct {
	mu       sync.Mutex
	Steps    []Step
	Tasks    []ai.Task
	Results  []ai.ToolResult
	Model    string
	position int
}

var _ ai.Agent = (*Agent)(nil)

func (f *Agent) Run(ctx context.Context, t ai.Task) (ai.Outcome, error) {
	f.mu.Lock()
	f.Tasks = append(f.Tasks, t)
	f.mu.Unlock()

	out := ai.Outcome{Model: f.Model}
	for {
		f.mu.Lock()
		if f.position >= len(f.Steps) {
			f.mu.Unlock()
			return out, errors.New("aitest: agent ran out of scripted steps")
		}

		step := f.Steps[f.position]
		f.position++
		f.mu.Unlock()

		out.Steps++
		if step.Err != nil {
			return out, step.Err
		}

		if len(step.Calls) == 0 {
			out.Text = step.Text

			out.Stopped = step.Stop
			if out.Stopped == "" {
				out.Stopped = ai.StopDone
			}

			return out, nil
		}

		for _, call := range step.Calls {
			out.Calls = append(out.Calls, call)
			r := t.Handle(ctx, call)
			f.mu.Lock()
			f.Results = append(f.Results, r)
			f.mu.Unlock()
		}
	}
}

type Generator struct {
	mu       sync.Mutex
	Respond  func(p ai.Prompt) (ai.Generated, error)
	Received []ai.Prompt
}

var _ ai.Generator = (*Generator)(nil)

func (f *Generator) Generate(_ context.Context, p ai.Prompt) (ai.Generated, error) {
	f.mu.Lock()
	f.Received = append(f.Received, p)
	f.mu.Unlock()

	if f.Respond == nil {
		return ai.Generated{}, errors.New("aitest: generator has no response")
	}

	return f.Respond(p)
}
