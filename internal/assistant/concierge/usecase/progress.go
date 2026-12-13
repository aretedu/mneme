package usecase

import "context"

type Step struct {
	Stage string `json:"stage"`
	Text  string `json:"text"`
}

type progressKey struct{}

func WithProgress(ctx context.Context, fn func(Step)) context.Context {
	return context.WithValue(ctx, progressKey{}, fn)
}

func Report(ctx context.Context, stage, text string) {
	if fn, ok := ctx.Value(progressKey{}).(func(Step)); ok && fn != nil {
		fn(Step{Stage: stage, Text: text})
	}
}
