package usecase

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/admin/visits/domain"
)

const (
	maxVisitors        = 200
	defaultVisitors    = 50
	maxViews           = 500
	defaultViews       = 100
	maxUserVisitors    = 50
	topRows            = 10
	maxSummaryDays     = 90
	defaultSummaryDays = 30
	recordTimeout      = 3 * time.Second
)

type Repository interface {
	Record(ctx context.Context, v domain.View) error
	Visitor(ctx context.Context, id uuid.UUID) (domain.Visitor, error)
	Visitors(ctx context.Context, f domain.Filter) ([]domain.Visitor, error)
	UserVisitors(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Visitor, error)
	Views(ctx context.Context, visitorIDs []uuid.UUID, before time.Time, limit int) ([]domain.View, error)
	Summary(ctx context.Context, since time.Time, zone string, top int) (domain.Summary, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
	Purge(ctx context.Context, before time.Time) (int, error)
}

type Names interface {
	Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

type Service struct {
	repo   Repository
	names  Names
	origin string
	now    func() time.Time
}

func NewService(repo Repository, names Names, origin string, now func() time.Time) *Service {
	return &Service{repo: repo, names: names, origin: origin, now: now}
}

func (s *Service) Record(ctx context.Context, hit domain.Hit) (uuid.UUID, bool) {
	path, ok := domain.NormalizePath(hit.Path)
	if !ok {
		return hit.VisitorID, false
	}

	visitorID, fresh := hit.VisitorID, false
	if visitorID == uuid.Nil() {
		visitorID, fresh = uuid.NewV4(), true
	}

	agent := domain.NormalizeUserAgent(hit.UserAgent)
	view := domain.View{
		ID: uuid.NewV7(), VisitorID: visitorID, UserID: hit.UserID, At: s.now().UTC(), Path: path,
		Referrer: domain.NormalizeReferrer(hit.Referrer, s.origin), IP: domain.NormalizeIP(hit.IP),
		Country: domain.NormalizeCountry(hit.Country), UserAgent: agent, Bot: domain.IsBot(agent, hit.Automated),
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if err := s.repo.Record(ctx, view); err != nil {
		slog.WarnContext(ctx, "page view not recorded", "err", err)
	}

	return visitorID, fresh
}

type VisitorPage struct {
	Visitors []domain.Visitor
	Names    map[uuid.UUID]string
}

func VisitorLimit(n int) int {
	return clamp(n, defaultVisitors, maxVisitors)
}

func SummaryDays(n int) int {
	return clamp(n, defaultSummaryDays, maxSummaryDays)
}

func (s *Service) Visitors(ctx context.Context, f domain.Filter) (VisitorPage, error) {
	f.Limit = VisitorLimit(f.Limit)

	list, err := s.repo.Visitors(ctx, f)
	if err != nil {
		return VisitorPage{}, err
	}

	return VisitorPage{Visitors: list, Names: s.lookup(ctx, list)}, nil
}

type VisitorDetail struct {
	Visitor domain.Visitor
	Name    string
	Views   []domain.View
}

func (s *Service) Visitor(ctx context.Context, id uuid.UUID, before time.Time, limit int) (VisitorDetail, error) {
	v, err := s.repo.Visitor(ctx, id)
	if err != nil {
		return VisitorDetail{}, err
	}

	views, err := s.repo.Views(ctx, []uuid.UUID{id}, before, clamp(limit, defaultViews, maxViews))
	if err != nil {
		return VisitorDetail{}, err
	}

	return VisitorDetail{Visitor: v, Name: s.lookup(ctx, []domain.Visitor{v})[derefID(v.UserID)], Views: views}, nil
}

type UserVisits struct {
	Visitors []domain.Visitor
	Views    []domain.View
}

func (s *Service) UserVisits(ctx context.Context, userID uuid.UUID, before time.Time, limit int) (UserVisits, error) {
	list, err := s.repo.UserVisitors(ctx, userID, maxUserVisitors)
	if err != nil {
		return UserVisits{}, err
	}

	if len(list) == 0 {
		return UserVisits{Visitors: list, Views: []domain.View{}}, nil
	}

	ids := make([]uuid.UUID, 0, len(list))
	for _, v := range list {
		ids = append(ids, v.ID)
	}

	views, err := s.repo.Views(ctx, ids, before, clamp(limit, defaultViews, maxViews))
	if err != nil {
		return UserVisits{}, err
	}

	return UserVisits{Visitors: list, Views: views}, nil
}

func (s *Service) Summary(ctx context.Context, days int, zone *time.Location) (domain.Summary, error) {
	days = SummaryDays(days)

	if zone == nil {
		zone = time.UTC
	}

	now := s.now().In(zone)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, zone).AddDate(0, 0, 1-days)

	return s.repo.Summary(ctx, start.UTC(), zone.String(), topRows)
}

func (s *Service) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	_, err := s.repo.DeleteUser(ctx, userID)

	return err
}

func (s *Service) Janitor(keep, every time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		ticker := time.NewTicker(every)
		defer ticker.Stop()

		for {
			if n, err := s.repo.Purge(ctx, s.now().Add(-keep)); err != nil {
				slog.WarnContext(ctx, "old visits not purged", "err", err)
			} else if n > 0 {
				slog.InfoContext(ctx, "old visits purged", "rows", n)
			}

			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	}
}

func (s *Service) lookup(ctx context.Context, list []domain.Visitor) map[uuid.UUID]string {
	ids := make([]uuid.UUID, 0, len(list))
	seen := map[uuid.UUID]bool{}

	for _, v := range list {
		if v.UserID != nil && !seen[*v.UserID] {
			seen[*v.UserID] = true
			ids = append(ids, *v.UserID)
		}
	}

	if len(ids) == 0 || s.names == nil {
		return map[uuid.UUID]string{}
	}

	names, err := s.names.Names(ctx, ids)
	if err != nil {
		slog.WarnContext(ctx, "visitor names unavailable", "err", err)

		return map[uuid.UUID]string{}
	}

	return names
}

func derefID(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil()
	}

	return *id
}

func clamp(n, fallback, maximum int) int {
	if n <= 0 {
		return fallback
	}

	return min(n, maximum)
}
