package main

import (
	"context"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/aretedu/mneme-admin/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		slog.Error("mneme-admin stopped", "err", err)
		os.Exit(1)
	}
}
