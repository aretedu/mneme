package app

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-users/internal/accounts"
	accountsdomain "github.com/aretedu/mneme-users/internal/accounts/domain"
)

var ErrUsage = errors.New("usage: users admin grant|revoke <email|user id>")

func RunAdmin(ctx context.Context, args []string, out io.Writer) error {
	if len(args) != 2 {
		return ErrUsage
	}

	roles := map[string]accountsdomain.Role{"grant": accountsdomain.RoleAdmin, "revoke": accountsdomain.RoleUser}

	role := roles[args[0]]
	if role == "" {
		return ErrUsage
	}

	cfg, err := LoadConfig(nil)
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, cfg.Accounts.DatabaseURL, "accounts")
	if err != nil {
		return err
	}
	defer pool.Close()

	auditPool, err := postgres.Connect(ctx, cfg.Audit.DatabaseURL, "audit")
	if err != nil {
		return err
	}
	defer auditPool.Close()

	module, err := accounts.New(cfg.Accounts, pool)
	if err != nil {
		return err
	}

	module.UseAudit(audit.NewStore(auditPool, "users"))

	user, err := module.Service().Resolve(ctx, args[1])
	if err != nil {
		return err
	}

	if err := module.Service().SetRole(ctx, user.ID, role); err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "%s (%s) is now %s\n", user.DisplayName, user.ID, role)

	return err
}
