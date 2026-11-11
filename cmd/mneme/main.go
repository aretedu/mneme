package main

import (
	"context"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/dev/mneme/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		slog.Error("mneme stopped", "err", err)
		os.Exit(1)
	}
}
