package cards

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/cards/cards"
	"github.com/aretedu/mneme/internal/cards/cards/adapter/out/drive"
	"github.com/aretedu/mneme/internal/cards/cards/adapter/out/processor"
	cardsconfig "github.com/aretedu/mneme/internal/cards/cards/config"
	"github.com/aretedu/mneme/internal/cards/decks"
	decksconfig "github.com/aretedu/mneme/internal/cards/decks/config"
	"github.com/aretedu/mneme/internal/cards/plugins"
	"github.com/aretedu/mneme/internal/cards/registry"
	registryusecase "github.com/aretedu/mneme/internal/cards/registry/usecase"
	"github.com/aretedu/mneme/internal/cards/review"
	reviewconfig "github.com/aretedu/mneme/internal/cards/review/config"
	"github.com/aretedu/mneme/internal/cards/transfer"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/drive/client"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/fetch"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/images"
)

const FileService = "cards"

type Config struct {
	Cards  cardsconfig.Config  `envPrefix:"CARDS_"`
	Decks  decksconfig.Config  `envPrefix:"DECKS_"`
	Review reviewconfig.Config `envPrefix:"REVIEW_"`
}

func (c Config) Validate() error {
	return errors.Join(c.Cards.Validate(), c.Decks.Validate(), c.Review.Validate())
}

type Deps struct {
	Files   *client.Client
	Authors registryusecase.Authors
}

type Group struct {
	plugins  *plugins.Module
	decks    *decks.Module
	cards    *cards.Module
	review   *review.Module
	registry *registry.Module
	transfer *transfer.Module
	events   *audit.Store
}

func New(cfg Config, db *pgxpool.Pool, events *audit.Store, deps Deps) (*Group, error) {
	files := drive.NewFiles(deps.Files)
	imageLimits := images.DefaultLimits()
	imageLimits.MaxBytes = cfg.Cards.MaxImageBytes
	imageProcessor := processor.NewProcessor(imageLimits)

	pluginsModule, err := plugins.New(db)
	if err != nil {
		return nil, fmt.Errorf("init plugins module: %w", err)
	}

	decksModule, err := decks.New(cfg.Decks, db)
	if err != nil {
		return nil, fmt.Errorf("init decks module: %w", err)
	}

	cardsModule, err := cards.New(cfg.Cards, db, decksModule, files, imageProcessor, pluginsModule)
	if err != nil {
		return nil, fmt.Errorf("init cards module: %w", err)
	}

	reviewModule, err := review.New(cfg.Review, db, reviewCards{cards: cardsModule, decks: decksModule})
	if err != nil {
		return nil, fmt.Errorf("init review module: %w", err)
	}

	registryModule := registry.New(
		registryDecks{decks: decksModule},
		registryCards{cards: cardsModule},
		deps.Authors,
		registryPlugins{plugins: pluginsModule},
	)

	transferLimits := format.DefaultLimits()
	transferLimits.MaxImageBytes = cfg.Cards.MaxImageBytes
	transferModule := transfer.New(
		transferDecks{decks: decksModule},
		transferCards{cards: cardsModule},
		transferImages{
			processor: imageProcessor, files: files, fetcher: fetch.New(fetchOptions(cfg.Cards.MaxImageBytes)),
		},
		transferReview{review: reviewModule},
		transferLimits,
	)

	decksModule.UseAudit(events)
	cardsModule.UseAudit(events)
	decksModule.OnDelete(cardsModule.DeleteByDeck)
	decksModule.OnDelete(reviewModule.ForgetDeck)
	cardsModule.OnDelete(reviewModule.Forget)

	return &Group{
		plugins: pluginsModule, decks: decksModule, cards: cardsModule, review: reviewModule,
		registry: registryModule, transfer: transferModule, events: events,
	}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.plugins.Routes(mux)
	g.decks.Routes(mux)
	g.cards.Routes(mux)
	g.review.Routes(mux)
	g.registry.Routes(mux)
	g.transfer.Routes(mux)

	return signedIn(httpx.Routes(mux))
}

func (g *Group) Plugins() *plugins.Module {
	return g.plugins
}

func (g *Group) Decks() *decks.Module {
	return g.decks
}

func (g *Group) Cards() *cards.Module {
	return g.cards
}

func (g *Group) Review() *review.Module {
	return g.review
}

func (g *Group) Transfer() *transfer.Module {
	return g.transfer
}

func (g *Group) ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return g.cards.ReleaseFiles(ctx, ownerID, fileIDs)
}

func (g *Group) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	data := userData{decks: g.decks, cards: g.cards, plugins: g.plugins, events: g.events}
	if _, err := data.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete cards data: %w", err)
	}

	return nil
}

func fetchOptions(maxBytes int64) fetch.Options {
	opts := fetch.DefaultOptions()
	opts.MaxBytes = maxBytes
	opts.UserAgent = "mneme-cards/1"

	return opts
}
