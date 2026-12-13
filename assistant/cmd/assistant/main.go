package main

import (
	"context"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/aretedu/mneme-assistant/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		slog.Error("mneme-assistant stopped", "err", err)
		os.Exit(1)
	}
}
