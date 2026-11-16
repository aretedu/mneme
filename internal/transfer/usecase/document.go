package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-kit/telemetry"
)

func (s *Service) Document(ctx context.Context, userID, deckID uuid.UUID) (Document, error) {
	_, doc, err := s.current(ctx, userID, deckID)
	return doc, err
}

func (s *Service) PlanDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, error) {
	plan, _, _, err := s.prepareEdit(ctx, userID, deckID, raw, version)
	return plan, err
}

func (s *Service) ApplyDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (_ Plan, _ Document, err error) {
	ctx, span := tracer.Start(ctx, "transfer.ApplyDocument", trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
	defer func() { telemetry.End(span, err) }()

	plan, changes, edit, err := s.prepareEdit(ctx, userID, deckID, raw, version)
	if err != nil {
		return Plan{}, Document{}, err
	}
	if !plan.Empty() {
		if plan.Created+plan.Updated+len(plan.Deleted)+plan.ImagesRemoved > 0 {
			if err := s.cards.Apply(ctx, userID, deckID, changes); err != nil {
				return Plan{}, Document{}, fmt.Errorf("apply cards: %w", err)
			}
		}
		if plan.Renamed || plan.DescriptionChanged {
			if _, err := s.decks.Update(ctx, userID, deckID, edit.Name, edit.Description); err != nil {
				return Plan{}, Document{}, fmt.Errorf("update deck: %w", err)
			}
		}
		slog.InfoContext(ctx, "deck document applied", "deck_id", deckID.String(),
			"created", plan.Created, "updated", plan.Updated, "deleted", len(plan.Deleted), "images_removed", plan.ImagesRemoved, "renamed", plan.Renamed)
	}
	span.SetAttributes(attribute.Int("mneme.created", plan.Created), attribute.Int("mneme.updated", plan.Updated), attribute.Int("mneme.deleted", len(plan.Deleted)))
	_, doc, err := s.current(ctx, userID, deckID)
	if err != nil {
		return Plan{}, Document{}, err
	}
	return plan, doc, nil
}

func (s *Service) prepareEdit(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, Changes, format.Edit, error) {
	if version == "" {
		return Plan{}, Changes{}, format.Edit{}, ErrNoVersion
	}
	state, doc, err := s.current(ctx, userID, deckID)
	if err != nil {
		return Plan{}, Changes{}, format.Edit{}, err
	}
	if version != doc.Version {
		return Plan{}, Changes{}, format.Edit{}, ErrStale
	}
	parsed, err := format.ParseJSON(raw, s.limits)
	if err != nil {
		return Plan{}, Changes{}, format.Edit{}, err
	}
	edit, err := format.ValidateEdit(parsed, s.limits)
	if err != nil {
		return Plan{}, Changes{}, format.Edit{}, err
	}
	plan, changes, err := diff(state, edit)
	if err != nil {
		return Plan{}, Changes{}, format.Edit{}, err
	}
	return plan, changes, edit, nil
}

type deckState struct {
	deck  Deck
	cards []Card
}

func (s *Service) current(ctx context.Context, userID, deckID uuid.UUID) (deckState, Document, error) {
	deck, err := s.decks.Get(ctx, userID, deckID)
	if err != nil {
		return deckState{}, Document{}, err
	}
	cards, err := s.cards.List(ctx, userID, deckID)
	if err != nil {
		return deckState{}, Document{}, fmt.Errorf("list cards: %w", err)
	}
	doc := format.Document{
		Format:  format.DocumentFormat,
		Version: format.DocumentVersion,
		Deck:    format.Deck{Name: deck.Name, Description: deck.Description},
		Cards:   make([]format.Card, 0, len(cards)),
	}
	for _, card := range cards {
		item := format.Card{ID: card.ID.String()}
		if front := richOnly(card.Front); front != nil {
			item.Front = front
		} else {
			item.Question = card.Title
		}
		if back := richOnly(card.Back); back != nil {
			item.Back = back
		} else {
			item.Answer = card.Content
		}
		if card.ImageFile != uuid.Nil() {
			item.Image = card.ImageFile.String()
		}
		doc.Cards = append(doc.Cards, item)
	}
	var body bytes.Buffer
	if err := format.WriteJSON(&body, doc); err != nil {
		return deckState{}, Document{}, fmt.Errorf("encode document: %w", err)
	}
	sum := sha256.Sum256(body.Bytes())
	return deckState{deck: deck, cards: cards}, Document{Body: body.Bytes(), Version: `"` + hex.EncodeToString(sum[:16]) + `"`}, nil
}

func diff(state deckState, edit format.Edit) (Plan, Changes, error) {
	var (
		plan     Plan
		changes  Changes
		problems []string
	)
	plan.Renamed = edit.Name != state.deck.Name
	plan.DescriptionChanged = edit.Description != state.deck.Description

	byID := make(map[uuid.UUID]Card, len(state.cards))
	for _, card := range state.cards {
		byID[card.ID] = card
	}
	kept := make(map[uuid.UUID]bool, len(edit.Cards))
	for i, item := range edit.Cards {
		row := i + 1
		if item.ID == uuid.Nil() {
			changes.Create = append(changes.Create, NewCard{Title: item.Question, Content: item.Answer, Front: item.Front, Back: item.Back})
			continue
		}
		card, ok := byID[item.ID]
		if !ok {
			problems = append(problems, fmt.Sprintf("card %d: id %s is not in this deck; remove the id to add it as a new card", row, item.ID))
			continue
		}
		kept[item.ID] = true
		switch {
		case item.Image == card.ImageFile:
		case item.Image == uuid.Nil():
			changes.DropImages = append(changes.DropImages, card.ID)
		default:
			problems = append(problems, fmt.Sprintf("card %d: the photo cannot be changed here; keep its id or remove the line to drop it", row))
			continue
		}
		if sideChanged(item.Question, item.Front, card.Title, card.Front) || sideChanged(item.Answer, item.Back, card.Content, card.Back) {
			changes.Update = append(changes.Update, CardEdit{ID: card.ID, Title: item.Question, Content: item.Answer, Front: item.Front, Back: item.Back})
		} else if item.Image == card.ImageFile {
			plan.Unchanged++
		}
	}
	if len(problems) > 0 {
		return Plan{}, Changes{}, &format.Error{Problems: problems}
	}
	for _, card := range state.cards {
		if !kept[card.ID] {
			changes.Delete = append(changes.Delete, card.ID)
			plan.Deleted = append(plan.Deleted, PlanCard{ID: card.ID, Question: card.Title})
		}
	}
	plan.Created = len(changes.Create)
	plan.Updated = len(changes.Update)
	plan.ImagesRemoved = len(changes.DropImages)
	return plan, changes, nil
}

func sideChanged(text string, doc *content.Document, currentText string, current content.Document) bool {
	if doc != nil {
		return !content.Equal(*doc, current)
	}
	return !content.IsPlain(current) || text != currentText
}
