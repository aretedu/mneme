package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
)

const pingTimeout = 5 * time.Second

func Connect(ctx context.Context, databaseURL, module string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, errors.New("database url is required")
	}

	poolCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	moduleAttr := attribute.String("mneme.module", module)
	poolCfg.ConnConfig.Tracer = otelpgx.NewTracer(
		otelpgx.WithSpanNameFunc(QueryName),
		otelpgx.WithMetricOperationName(func(_ context.Context, sql string) string { return QueryName(sql) }),
		otelpgx.WithTracerAttributes(moduleAttr),
		otelpgx.WithMeterAttributes(moduleAttr),
		otelpgx.WithDisableConnectionDetailsInAttributes(),
	)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := otelpgx.RecordStats(pool, otelpgx.WithStatsAttributes(moduleAttr)); err != nil {
		pool.Close()
		return nil, fmt.Errorf("record pool stats: %w", err)
	}

	return pool, nil
}

func QueryName(sql string) string {
	const prefix = "-- name: "

	sql = strings.TrimSpace(sql)
	if rest, ok := strings.CutPrefix(sql, prefix); ok {
		line, _, _ := strings.Cut(rest, "\n")
		if fields := strings.Fields(line); len(fields) > 0 && !strings.HasPrefix(fields[0], ":") {
			return fields[0]
		}

		return "query"
	}

	if fields := strings.Fields(sql); len(fields) > 0 {
		return strings.ToUpper(fields[0])
	}

	return "query"
}
