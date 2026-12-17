package deckops

import (
	"context"
	"uuid"
)

type DeckProgress struct {
	Deck    string `json:"deck"`
	Cards   int    `json:"cards"`
	New     int    `json:"never_reviewed"`
	Due     int    `json:"due_now"`
	Learned int    `json:"learned"`
}

type HardCard struct {
	Deck     string `json:"deck"`
	Question string `json:"question"`
	Forgot   int    `json:"times_forgotten"`
}

type Progress struct {
	Cards         int            `json:"cards"`
	New           int            `json:"never_reviewed"`
	Due           int            `json:"due_now"`
	Learned       int            `json:"learned"`
	ReviewedToday int            `json:"answers_today"`
	NewToday      int            `json:"new_cards_started_today"`
	Reviewed7     int            `json:"answers_last_7_days"`
	Reviewed30    int            `json:"answers_last_30_days"`
	ActiveDays30  int            `json:"days_with_reviews_last_30_days"`
	RecallPercent *int           `json:"recall_percent_last_30_days"`
	Decks         []DeckProgress `json:"decks"`
	MoreDecks     int            `json:"more_decks_not_listed,omitempty"`
	Hard          []HardCard     `json:"hardest_cards"`
}

type Learning interface {
	Progress(ctx context.Context, userID uuid.UUID, deckID, timezone string) (Progress, error)
}
