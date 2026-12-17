package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/aretedu/mneme/internal/admin/visits/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/admin/visits/domain"
	"github.com/aretedu/mneme/internal/admin/visits/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Record(ctx context.Context, v domain.View) error {
	if err := r.queries.UpsertVisitor(ctx, dbgen.UpsertVisitorParams{
		ID: v.VisitorID, UserID: v.UserID, At: v.At, Ip: v.IP, Country: v.Country, UserAgent: v.UserAgent, Bot: v.Bot,
	}); err != nil {
		return fmt.Errorf("upsert visitor: %w", err)
	}

	if err := r.queries.InsertView(ctx, dbgen.InsertViewParams{
		ID: v.ID, VisitorID: v.VisitorID, UserID: v.UserID, At: v.At, Path: v.Path, Referrer: v.Referrer,
		Ip: v.IP, Country: v.Country, UserAgent: v.UserAgent, Bot: v.Bot,
	}); err != nil {
		return fmt.Errorf("insert page view: %w", err)
	}

	return nil
}

func (r *Repository) Visitor(ctx context.Context, id uuid.UUID) (domain.Visitor, error) {
	row, err := r.queries.GetVisitor(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Visitor{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Visitor{}, fmt.Errorf("select visitor: %w", err)
	}

	return visitor(row), nil
}

func (r *Repository) Visitors(ctx context.Context, f domain.Filter) ([]domain.Visitor, error) {
	params := dbgen.ListVisitorsParams{
		Kind: string(f.Kind), Ip: f.IP, BeforeID: f.BeforeID, RowLimit: int32(f.Limit),
	}
	if !f.Before.IsZero() {
		params.Before = &f.Before
	}

	rows, err := r.queries.ListVisitors(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("select visitors: %w", err)
	}

	return visitors(rows), nil
}

func (r *Repository) UserVisitors(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Visitor, error) {
	rows, err := r.queries.ListUserVisitors(ctx, dbgen.ListUserVisitorsParams{UserID: &userID, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select user visitors: %w", err)
	}

	return visitors(rows), nil
}

func (r *Repository) Views(
	ctx context.Context, visitorIDs []uuid.UUID, before time.Time, limit int,
) ([]domain.View, error) {
	params := dbgen.ListViewsParams{VisitorIds: visitorIDs, RowLimit: int32(limit)}
	if !before.IsZero() {
		params.Before = &before
	}

	rows, err := r.queries.ListViews(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("select page views: %w", err)
	}

	out := make([]domain.View, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.View{
			ID: row.ID, VisitorID: row.VisitorID, UserID: row.UserID, At: row.At, Path: row.Path,
			Referrer: row.Referrer, IP: row.Ip, Country: row.Country, UserAgent: row.UserAgent, Bot: row.Bot,
		})
	}

	return out, nil
}

func (r *Repository) Summary(ctx context.Context, since time.Time, zone string, top int) (domain.Summary, error) {
	totals, err := r.queries.SummaryTotals(ctx, since)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("select visit totals: %w", err)
	}

	days, err := r.queries.SummaryDays(ctx, dbgen.SummaryDaysParams{Zone: zone, Since: since})
	if err != nil {
		return domain.Summary{}, fmt.Errorf("select visit days: %w", err)
	}

	paths, err := r.queries.TopPaths(ctx, dbgen.TopPathsParams{Since: since, RowLimit: int32(top)})
	if err != nil {
		return domain.Summary{}, fmt.Errorf("select top paths: %w", err)
	}

	referrers, err := r.queries.TopReferrers(ctx, dbgen.TopReferrersParams{Since: since, RowLimit: int32(top)})
	if err != nil {
		return domain.Summary{}, fmt.Errorf("select top referrers: %w", err)
	}

	countries, err := r.queries.TopCountries(ctx, dbgen.TopCountriesParams{Since: since, RowLimit: int32(top)})
	if err != nil {
		return domain.Summary{}, fmt.Errorf("select top countries: %w", err)
	}

	out := domain.Summary{
		Visitors: int(totals.Visitors), Guests: int(totals.Guests), Users: int(totals.Users),
		Views: int(totals.Views), Bots: int(totals.Bots),
		Days:      make([]domain.Day, 0, len(days)),
		Paths:     make([]domain.Count, 0, len(paths)),
		Referrers: make([]domain.Count, 0, len(referrers)),
		Countries: make([]domain.Count, 0, len(countries)),
	}

	for _, d := range days {
		out.Days = append(out.Days, domain.Day{Day: d.Day, Visitors: int(d.Visitors), Views: int(d.Views)})
	}

	for _, p := range paths {
		out.Paths = append(out.Paths, domain.Count{Key: p.Key, N: int(p.N)})
	}

	for _, p := range referrers {
		out.Referrers = append(out.Referrers, domain.Count{Key: p.Key, N: int(p.N)})
	}

	for _, p := range countries {
		out.Countries = append(out.Countries, domain.Count{Key: p.Key, N: int(p.N)})
	}

	return out, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	views, err := r.queries.DeleteUserViews(ctx, &userID)
	if err != nil {
		return 0, fmt.Errorf("delete user page views: %w", err)
	}

	visitorRows, err := r.queries.DeleteUserVisitors(ctx, &userID)
	if err != nil {
		return 0, fmt.Errorf("delete user visitors: %w", err)
	}

	return int(views + visitorRows), nil
}

func (r *Repository) Purge(ctx context.Context, before time.Time) (int, error) {
	views, err := r.queries.DeleteViewsBefore(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("delete old page views: %w", err)
	}

	visitorRows, err := r.queries.DeleteVisitorsBefore(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("delete old visitors: %w", err)
	}

	return int(views + visitorRows), nil
}

func visitor(row dbgen.Visitor) domain.Visitor {
	return domain.Visitor{
		ID: row.ID, UserID: row.UserID, FirstSeenAt: row.FirstSeenAt, LastSeenAt: row.LastSeenAt, IP: row.Ip,
		Country: row.Country, UserAgent: row.UserAgent, Bot: row.Bot, Views: int(row.Views),
	}
}

func visitors(rows []dbgen.Visitor) []domain.Visitor {
	out := make([]domain.Visitor, 0, len(rows))
	for _, row := range rows {
		out = append(out, visitor(row))
	}

	return out
}
