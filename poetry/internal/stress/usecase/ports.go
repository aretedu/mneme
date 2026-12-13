package usecase

import (
	"context"
	"time"

	"github.com/aretedu/mneme-poetry/internal/stress/domain"
)

type Repository interface {
	Lookup(ctx context.Context, words []string) (map[string]string, error)
	Dictionary(ctx context.Context) (domain.Dictionary, bool, error)
	Replace(ctx context.Context, digest string, now time.Time, next func() ([]domain.Entry, error)) (int, error)
}

type Clock func() time.Time
