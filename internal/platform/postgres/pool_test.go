package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dev/mneme/internal/platform/postgres"
)

func TestQueryName(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{sql: "-- name: GetCard :one\nSELECT id FROM cards WHERE id = $1", want: "GetCard"},
		{sql: "  -- name: DeleteReviewLogByCards :exec\nDELETE FROM review_log", want: "DeleteReviewLogByCards"},
		{sql: "select 1", want: "SELECT"},
		{sql: "begin", want: "BEGIN"},
		{sql: "", want: "query"},
		{sql: "-- name: \nSELECT 1", want: "query"},
		{sql: "-- name: :one\nSELECT 1", want: "query"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			require.Equal(t, tt.want, postgres.QueryName(tt.sql))
		})
	}
}

func TestConnectRejectsBadURLs(t *testing.T) {
	_, err := postgres.Connect(context.Background(), " ", "cards")
	require.ErrorContains(t, err, "database url is required")

	_, err = postgres.Connect(context.Background(), "postgres://%zz", "cards")
	require.ErrorContains(t, err, "parse database url")
}
