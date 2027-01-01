package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/catalog"
	"github.com/yoru0/maidata/internal/config"
	"github.com/yoru0/maidata/internal/ops"
	"github.com/yoru0/maidata/internal/tui"
	"github.com/yoru0/maidata/internal/zetaraku"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "maidata:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}

	program := tea.NewProgram(tui.NewModel(cfg, catalog.Operations(fetchConstants)))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run TUI: %w", err)
	}
	return nil
}

func fetchConstants(ctx context.Context) (ops.ConstantSource, error) {
	db, err := zetaraku.NewClient("").Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return db, nil
}
