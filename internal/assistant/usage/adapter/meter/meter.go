package meter

import (
	"context"

	"github.com/aretedu/mneme/internal/assistant/usage/domain"
	"github.com/aretedu/mneme/internal/assistant/usage/usecase"
	"github.com/aretedu/mneme/kit/ai"
)

type Charger interface {
	Charge(ctx context.Context, model string, spend domain.Spend)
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
	ctx = usecase.WithFeature(ctx, usecase.FeatureFrom(ctx, usecase.FeatureJev))
	v, err := c.next.Classify(ctx, x)
	c.charger.Charge(ctx, name(v.Model, c.model), domain.Spend{Input: v.InputTokens})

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
	a.charger.Charge(ctx, name(out.Model, a.model), domain.Spend{
		Input: out.Usage.InputTokens, CacheRead: out.Usage.CacheReadTokens, CacheWrite: out.Usage.CacheWriteTokens,
		Output: out.Usage.OutputTokens,
	})

	return out, err
}

func name(reported, configured string) string {
	if reported != "" {
		return reported
	}

	return configured
}
