package main

import (
	"context"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/aretedu/mneme-cards/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		slog.Error("mneme stopped", "err", err)
		os.Exit(1)
	}
}
