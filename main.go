package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/th0jensen/gitrealserious/internal/model"
)

func main() {
	m, err := model.NewModel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initialising: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(*m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Runtime error: %v\n", err)
		os.Exit(1)
	}
}
