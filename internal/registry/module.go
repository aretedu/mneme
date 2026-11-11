package registry

import (
	"net/http"

	"github.com/aretedu/mneme-cards/internal/registry/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/registry/usecase"
)

type Module struct {
	rest *rest.Handler
}

func New(decks usecase.Decks, cards usecase.Cards, authors usecase.Authors) *Module {
	return &Module{rest: rest.NewHandler(usecase.NewService(decks, cards, authors))}
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}
