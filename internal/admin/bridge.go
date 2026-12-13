package admin

import (
	"context"
	"uuid"

	"github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/admin/journal/domain"
	journalusecase "github.com/aretedu/mneme/internal/admin/journal/usecase"
)

type journalBridge struct {
	journal *journalusecase.Service
}

var _ usecase.Journal = journalBridge{}

func (b journalBridge) Begin(ctx context.Context, e usecase.JournalEntry) (uuid.UUID, error) {
	a, err := b.journal.Begin(ctx, domain.Action{
		AdminID: e.AdminID, TargetUserID: e.Target, TargetName: e.TargetName, Action: e.Action, Reason: e.Reason,
		Payload: e.Payload,
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	return a.ID, nil
}

func (b journalBridge) Finish(ctx context.Context, id uuid.UUID, failure error) {
	b.journal.Finish(ctx, id, failure)
}

func (b journalBridge) Actions(ctx context.Context, target uuid.UUID) ([]usecase.JournalEntry, error) {
	actions, err := b.journal.Actions(ctx, target)
	if err != nil {
		return nil, err
	}

	out := make([]usecase.JournalEntry, 0, len(actions))
	for _, a := range actions {
		out = append(out, usecase.JournalEntry{
			ID: a.ID, AdminID: a.AdminID, Target: a.TargetUserID, TargetName: a.TargetName, Action: a.Action,
			Reason: a.Reason, Payload: a.Payload, Outcome: string(a.Outcome), Error: a.Error, At: a.At,
			FinishedAt: a.FinishedAt,
		})
	}

	return out, nil
}

func (b journalBridge) View(ctx context.Context, adminID, target uuid.UUID, section string) {
	b.journal.View(ctx, adminID, target, section)
}

func (b journalBridge) Views(ctx context.Context, target uuid.UUID) ([]usecase.JournalView, error) {
	views, err := b.journal.Views(ctx, target)
	if err != nil {
		return nil, err
	}

	out := make([]usecase.JournalView, 0, len(views))
	for _, v := range views {
		out = append(out, usecase.JournalView{AdminID: v.AdminID, Section: v.Section, At: v.At})
	}

	return out, nil
}
