package console

import (
	"time"

	"google.golang.org/grpc"

	"github.com/aretedu/mneme-admin/internal/console/adapter/in/rest"
	"github.com/aretedu/mneme-admin/internal/console/usecase"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
)

type Journal = usecase.Journal

type Upstream struct {
	Conn    grpc.ClientConnInterface
	Timeout time.Duration
}

type Upstreams struct {
	Users     Upstream
	Cards     Upstream
	Drive     Upstream
	Billing   Upstream
	Assistant Upstream
}

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(up Upstreams, journal Journal) *Module {
	clients := usecase.Clients{
		Users:     usersv1.NewAdminServiceClient(up.Users.Conn),
		Cards:     cardsv1.NewAdminServiceClient(up.Cards.Conn),
		Drive:     drivev1.NewAdminServiceClient(up.Drive.Conn),
		Billing:   billingv1.NewAdminServiceClient(up.Billing.Conn),
		Assistant: assistantv1.NewAdminServiceClient(up.Assistant.Conn),
		Audit: map[string]auditv1.AuditServiceClient{
			usecase.ServiceUsers:     auditv1.NewAuditServiceClient(up.Users.Conn),
			usecase.ServiceCards:     auditv1.NewAuditServiceClient(up.Cards.Conn),
			usecase.ServiceDrive:     auditv1.NewAuditServiceClient(up.Drive.Conn),
			usecase.ServiceBilling:   auditv1.NewAuditServiceClient(up.Billing.Conn),
			usecase.ServiceAssistant: auditv1.NewAuditServiceClient(up.Assistant.Conn),
		},
	}

	service := usecase.NewService(clients, journal, usecase.Settings{Timeouts: map[string]time.Duration{
		usecase.ServiceUsers:     up.Users.Timeout,
		usecase.ServiceCards:     up.Cards.Timeout,
		usecase.ServiceDrive:     up.Drive.Timeout,
		usecase.ServiceBilling:   up.Billing.Timeout,
		usecase.ServiceAssistant: up.Assistant.Timeout,
	}})

	return &Module{service: service, rest: rest.NewHandler(service)}
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}
