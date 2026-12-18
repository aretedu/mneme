package decks

import (
	"context"
	"crypto/rand"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/decks/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/decks/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/cards/decks/config"
	"github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/decks/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), time.Now, rand.Text)
}

func NewWith(cfg config.Config, repo usecase.Repository, clock usecase.Clock, secret usecase.Secrets) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, clock, secret)

	return &Module{service: service, rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Unpublish(ctx context.Context, userID, deckID uuid.UUID) (domain.Deck, error) {
	return m.service.SetVisibility(ctx, userID, deckID, domain.Private)
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Exists(ctx context.Context, userID, deckID uuid.UUID) (bool, error) {
	return m.service.Exists(ctx, userID, deckID)
}

func (m *Module) Get(ctx context.Context, userID, deckID uuid.UUID) (domain.Deck, error) {
	return m.service.Get(ctx, userID, deckID)
}

func (m *Module) Create(ctx context.Context, userID uuid.UUID, name, description string) (domain.Deck, error) {
	return m.service.Create(ctx, userID, usecase.DeckInput{Name: name, Description: description})
}

func (m *Module) Update(ctx context.Context, userID, deckID uuid.UUID, name, description string) (domain.Deck, error) {
	return m.service.Update(ctx, userID, deckID, usecase.DeckInput{Name: name, Description: description})
}

func (m *Module) List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error) {
	return m.service.List(ctx, userID)
}

func (m *Module) Folders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error) {
	return m.service.ListFolders(ctx, userID)
}

func (m *Module) CreateFolder(
	ctx context.Context, userID uuid.UUID, name string, parentID *uuid.UUID,
) (domain.Folder, error) {
	return m.service.CreateFolder(ctx, userID, name, parentID)
}

func (m *Module) SetAILock(ctx context.Context, userID, deckID uuid.UUID, locked bool) (domain.Deck, error) {
	return m.service.SetAILock(ctx, userID, deckID, locked)
}

func (m *Module) Move(ctx context.Context, userID, deckID uuid.UUID, folderID *uuid.UUID) (domain.Deck, error) {
	return m.service.MoveDeck(ctx, userID, deckID, folderID)
}

func (m *Module) Delete(ctx context.Context, userID, deckID uuid.UUID) error {
	return m.service.Delete(ctx, userID, deckID)
}

func (m *Module) Public(ctx context.Context, deckID uuid.UUID) (domain.Deck, error) {
	return m.service.Public(ctx, deckID)
}

func (m *Module) Shared(ctx context.Context, token string) (domain.Deck, error) {
	return m.service.Shared(ctx, token)
}

func (m *Module) ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Deck, error) {
	return m.service.ListPublic(ctx, query, limit, offset)
}

func (m *Module) CreateCopy(ctx context.Context, userID uuid.UUID, source domain.Deck) (domain.Deck, error) {
	return m.service.CreateCopy(ctx, userID, source)
}

func (m *Module) CountCopy(ctx context.Context, sourceID uuid.UUID) error {
	return m.service.CountCopy(ctx, sourceID)
}

func (m *Module) DeleteAllForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	decks, err := m.service.List(ctx, userID)
	if err != nil {
		return 0, err
	}

	for _, deck := range decks {
		if err := m.service.Delete(ctx, userID, deck.ID); err != nil {
			return 0, err
		}
	}

	if _, err := m.service.DeleteUserFolders(ctx, userID); err != nil {
		return 0, err
	}

	return len(decks), nil
}

func (m *Module) OnDelete(hook func(ctx context.Context, userID, deckID uuid.UUID) error) {
	m.service.OnDelete(hook)
}
