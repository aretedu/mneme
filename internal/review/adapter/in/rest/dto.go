package rest

import (
	"time"
	"uuid"

	"github.com/dev/anki/internal/review/domain"
	"github.com/dev/anki/internal/review/usecase"
)

type answerRequest struct {
	Grade string `json:"grade"`
}

type stateResponse struct {
	CardID       uuid.UUID  `json:"cardId"`
	New          bool       `json:"new"`
	Ease         float64    `json:"ease"`
	IntervalDays int        `json:"intervalDays"`
	Repetitions  int        `json:"repetitions"`
	Lapses       int        `json:"lapses"`
	DueAt        *time.Time `json:"dueAt"`
	ReviewedAt   *time.Time `json:"reviewedAt"`
}

type itemResponse struct {
	ID      uuid.UUID     `json:"id"`
	DeckID  uuid.UUID     `json:"deckId"`
	Title   string        `json:"title"`
	Content string        `json:"content"`
	State   stateResponse `json:"state"`
}

type queueResponse struct {
	Due   int            `json:"due"`
	New   int            `json:"new"`
	Cards []itemResponse `json:"cards"`
}

func toStateResponse(state domain.State) stateResponse {
	out := stateResponse{
		CardID:       state.CardID,
		New:          state.IsNew(),
		Ease:         state.Ease,
		IntervalDays: state.IntervalDays,
		Repetitions:  state.Repetitions,
		Lapses:       state.Lapses,
	}
	if !state.IsNew() {
		out.DueAt = &state.DueAt
		out.ReviewedAt = &state.ReviewedAt
	}
	return out
}

func toQueueResponse(queue usecase.Queue) queueResponse {
	cards := make([]itemResponse, 0, len(queue.Items))
	for _, item := range queue.Items {
		cards = append(cards, itemResponse{
			ID:      item.Card.ID,
			DeckID:  item.Card.DeckID,
			Title:   item.Card.Title,
			Content: item.Card.Content,
			State:   toStateResponse(item.State),
		})
	}
	return queueResponse{Due: queue.Due, New: queue.New, Cards: cards}
}
