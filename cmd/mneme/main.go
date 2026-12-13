package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	_ "time/tzdata"

	"github.com/aretedu/mneme/internal/mneme"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "admin" {
		if err := mneme.GrantRole(context.Background(), os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}

		return
	}

	if err := mneme.Run(context.Background()); err != nil {
		slog.Error("mneme stopped", "err", err)
		os.Exit(1)
	}
}
