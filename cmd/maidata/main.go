package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/config"
	"github.com/yoru0/maidata/internal/tui"
)

func main() {
	p := tea.NewProgram(tui.InitialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}

func run() error {
	config, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}

	fmt.Print(config)

	return nil
}
