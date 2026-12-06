package meter

import (
	"context"

	"github.com/aretedu/mneme-ai"
)

type Charger interface {
	Charge(ctx context.Context, model string, input, output int)
}

type classifier struct {
	next    ai.Classifier
	charger Charger
	model   string
}

func Classifier(next ai.Classifier, charger Charger, model string) ai.Classifier {
	return classifier{next: next, charger: charger, model: model}
}

func (c classifier) Classify(ctx context.Context, x ai.Classification) (ai.Verdict, error) {
	v, err := c.next.Classify(ctx, x)
	c.charger.Charge(ctx, name(v.Model, c.model), v.InputTokens, 0)
	return v, err
}

type agent struct {
	next    ai.Agent
	charger Charger
	model   string
}

func Agent(next ai.Agent, charger Charger, model string) ai.Agent {
	return agent{next: next, charger: charger, model: model}
}

func (a agent) Run(ctx context.Context, t ai.Task) (ai.Outcome, error) {
	out, err := a.next.Run(ctx, t)
	a.charger.Charge(ctx, name(out.Model, a.model), out.Usage.InputTokens, out.Usage.OutputTokens)
	return out, err
}

type generator struct {
	next    ai.Generator
	charger Charger
	model   string
}

func Generator(next ai.Generator, charger Charger, model string) ai.Generator {
	return generator{next: next, charger: charger, model: model}
}

func (g generator) Generate(ctx context.Context, p ai.Prompt) (ai.Generated, error) {
	out, err := g.next.Generate(ctx, p)
	g.charger.Charge(ctx, name(out.Model, g.model), out.Usage.InputTokens, out.Usage.OutputTokens)
	return out, err
}

func name(reported, configured string) string {
	if reported != "" {
		return reported
	}
	return configured
}
