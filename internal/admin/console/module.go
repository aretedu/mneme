package console

import (
	"github.com/aretedu/mneme/internal/admin/console/adapter/in/rest"
	"github.com/aretedu/mneme/internal/admin/console/usecase"
)

type (
	Journal = usecase.Journal
	Sources = usecase.Sources
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(sources Sources, journal Journal) *Module {
	service := usecase.NewService(sources, journal)

	return &Module{service: service, rest: rest.NewHandler(service)}
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}
