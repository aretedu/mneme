package tools

import (
	"errors"

	"github.com/aretedu/mneme/internal/assistant/deckops"
)

type (
	Deck         = deckops.Deck
	Document     = deckops.Document
	Imported     = deckops.Imported
	DeletedCard  = deckops.DeletedCard
	Plan         = deckops.Plan
	Cards        = deckops.Cards
	RefusalError = deckops.RefusalError
)

var ErrReadOnly = errors.New("this connection can only read decks; reconnect mneme with write access to change them")
