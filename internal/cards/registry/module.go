package registry

import (
	"net/http"

	"github.com/aretedu/mneme/internal/cards/registry/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/registry/usecase"
)

type Module struct {
	rest    *rest.Handler
	plugins *rest.PluginsHandler
}

func New(decks usecase.Decks, cards usecase.Cards, authors usecase.Authors, plugins usecase.Plugins) *Module {
	return &Module{
		rest: rest.NewHandler(usecase.NewService(decks, cards, authors)), plugins: rest.NewPluginsHandler(plugins),
	}
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
	m.plugins.Routes(mux)
}
