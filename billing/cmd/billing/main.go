package main

import (
	"context"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/aretedu/mneme-billing/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		slog.Error("mneme-billing stopped", "err", err)
		os.Exit(1)
	}
}
