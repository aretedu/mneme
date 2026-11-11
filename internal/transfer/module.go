package transfer

import (
	"net/http"
	"time"

	"github.com/aretedu/mneme-cards/internal/transfer/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
)

const (
	concurrentImports = 2
	importQueueWait   = 5 * time.Second
)

type Module struct {
	rest *rest.Handler
}

func New(decks usecase.Decks, cards usecase.Cards, images usecase.Images, limits format.Limits) *Module {
	service := usecase.NewService(decks, cards, images, limits, concurrentImports, importQueueWait)
	return &Module{rest: rest.NewHandler(service, limits)}
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}
