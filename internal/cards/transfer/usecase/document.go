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

	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/kit/telemetry"
)

func (s *Service) Document(ctx context.Context, userID, deckID uuid.UUID) (Document, error) {
	_, doc, err := s.current(ctx, userID, deckID)
	return doc, err
}

func (s *Service) PlanDocument(
	ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string,
) (Plan, error) {
	plan, _, _, err := s.prepareEdit(ctx, userID, deckID, raw, version)
	return plan, err
}

func (s *Service) ApplyDocument(
	ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string,
) (_ Plan, _ Document, err error) {
	ctx, span := tracer.Start(ctx, "transfer.ApplyDocument",
		trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
	defer func() { telemetry.End(span, err) }()

	plan, changes, edit, err := s.prepareEdit(ctx, userID, deckID, raw, version)
	if err != nil {
		return Plan{}, Document{}, err
	}

	if !plan.Empty() {
		if plan.TouchesCards() {
			if err := s.attach(ctx, userID, &changes); err != nil {
				return Plan{}, Document{}, err
			}

			if err := s.cards.Apply(ctx, userID, deckID, changes.Changes); err != nil {
				return Plan{}, Document{}, fmt.Errorf("apply cards: %w", err)
			}
		}

		if plan.Renamed || plan.DescriptionChanged {
			if _, err := s.decks.Update(ctx, userID, deckID, edit.Name, edit.Description); err != nil {
				return Plan{}, Document{}, fmt.Errorf("update deck: %w", err)
			}
		}

		slog.InfoContext(ctx, "deck document applied", "deck_id", deckID.String(),
			"created", plan.Created, "updated", plan.Updated, "deleted", len(plan.Deleted),
			"images_removed", plan.ImagesRemoved, "images_added", plan.ImagesAdded, "renamed", plan.Renamed)
	}

	span.SetAttributes(
		attribute.Int("mneme.created", plan.Created),
		attribute.Int("mneme.updated", plan.Updated),
		attribute.Int("mneme.deleted", len(plan.Deleted)),
	)

	_, doc, err := s.current(ctx, userID, deckID)
	if err != nil {
		return Plan{}, Document{}, err
	}

	return plan, doc, nil
}

type pendingImage struct {
	create int
	cardID uuid.UUID
	ref    format.ImageRef
}

type pendingChanges struct {
	Changes

	images []pendingImage
}

func (s *Service) attach(ctx context.Context, userID uuid.UUID, changes *pendingChanges) error {
	if len(changes.images) == 0 {
		return nil
	}

	refs := make([]format.ImageRef, len(changes.images))
	for i, p := range changes.images {
		refs[i] = p.ref
	}

	pictures, err := s.resolve(ctx, userID, refs)
	if err != nil {
		return err
	}

	for i, p := range changes.images {
		if p.cardID == uuid.Nil() {
			changes.Create[p.create].Image = pictures[i]
			continue
		}

		changes.Images = append(changes.Images, CardPicture{CardID: p.cardID, Picture: *pictures[i]})
	}

	return nil
}

func (s *Service) prepareEdit(
	ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string,
) (Plan, pendingChanges, format.Edit, error) {
	if version == "" {
		return Plan{}, pendingChanges{}, format.Edit{}, ErrNoVersion
	}

	state, doc, err := s.current(ctx, userID, deckID)
	if err != nil {
		return Plan{}, pendingChanges{}, format.Edit{}, err
	}

	if version != doc.Version {
		return Plan{}, pendingChanges{}, format.Edit{}, ErrStale
	}

	parsed, err := format.ParseJSON(raw, s.limits)
	if err != nil {
		return Plan{}, pendingChanges{}, format.Edit{}, err
	}

	edit, err := format.ValidateEdit(parsed, s.limits)
	if err != nil {
		return Plan{}, pendingChanges{}, format.Edit{}, err
	}

	plan, changes, err := diff(state, edit)
	if err != nil {
		return Plan{}, pendingChanges{}, format.Edit{}, err
	}

	return plan, changes, edit, nil
}

type deckState struct {
	deck  Deck
	cards []Card
}

func (s *Service) load(ctx context.Context, userID, deckID uuid.UUID) (deckState, error) {
	deck, err := s.decks.Get(ctx, userID, deckID)
	if err != nil {
		return deckState{}, err
	}

	cards, err := s.cards.List(ctx, userID, deckID)
	if err != nil {
		return deckState{}, fmt.Errorf("list cards: %w", err)
	}

	return deckState{deck: deck, cards: cards}, nil
}

func render(state deckState, withIDs bool) format.Document {
	doc := format.Document{
		Format:  format.DocumentFormat,
		Version: format.DocumentVersion,
		Deck:    format.Deck{Name: state.deck.Name, Description: state.deck.Description},
		Cards:   make([]format.Card, 0, len(state.cards)),
	}
	for _, card := range state.cards {
		item := format.Card{}
		if withIDs {
			item.ID = card.ID.String()
		}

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

	return doc
}

func (s *Service) current(ctx context.Context, userID, deckID uuid.UUID) (deckState, Document, error) {
	state, err := s.load(ctx, userID, deckID)
	if err != nil {
		return deckState{}, Document{}, err
	}

	var body bytes.Buffer
	if err := format.WriteJSON(&body, render(state, true)); err != nil {
		return deckState{}, Document{}, fmt.Errorf("encode document: %w", err)
	}

	sum := sha256.Sum256(body.Bytes())

	return state, Document{Body: body.Bytes(), Version: `"` + hex.EncodeToString(sum[:16]) + `"`}, nil
}

func diff(state deckState, edit format.Edit) (Plan, pendingChanges, error) {
	var (
		plan     Plan
		changes  pendingChanges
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
			if !item.Image.Empty() {
				changes.images = append(changes.images, pendingImage{create: len(changes.Create), ref: item.Image})
			}

			changes.Create = append(changes.Create, NewCard{
				Title: item.Question, Content: item.Answer, Front: item.Front, Back: item.Back,
			})

			continue
		}

		card, ok := byID[item.ID]
		if !ok {
			problems = append(problems, fmt.Sprintf(
				"card %d: id %s is not in this deck; remove the id to add it as a new card", row, item.ID,
			))

			continue
		}

		kept[item.ID] = true

		imageSame := item.Image.URL == "" && item.Image.File == card.ImageFile
		switch {
		case imageSame:
		case item.Image.Empty():
			changes.DropImages = append(changes.DropImages, card.ID)
		default:
			changes.images = append(changes.images, pendingImage{cardID: card.ID, ref: item.Image})
		}

		questionChanged := sideChanged(item.Question, item.Front, card.Title, card.Front)
		answerChanged := sideChanged(item.Answer, item.Back, card.Content, card.Back)

		if questionChanged || answerChanged {
			changes.Update = append(changes.Update, CardEdit{
				ID: card.ID, Title: item.Question, Content: item.Answer, Front: item.Front, Back: item.Back,
			})
		} else if imageSame {
			plan.Unchanged++
		}
	}

	if len(problems) > 0 {
		return Plan{}, pendingChanges{}, &format.Error{Problems: problems}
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
	plan.ImagesAdded = len(changes.images)

	return plan, changes, nil
}

func sideChanged(text string, doc *content.Document, currentText string, current content.Document) bool {
	if doc != nil {
		return !content.Equal(*doc, current)
	}

	return !content.IsPlain(current) || text != currentText
}
