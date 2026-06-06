package model

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/th0jensen/gitrealserious/internal/util"
)

type model struct {
	repos []string
}

func NewModel() (*model, error) {
	repos, err := util.LoadRepos()
	if err != nil {
		return nil, fmt.Errorf("failed to find git repos: %w", err)
	}

	return &model{repos: repos}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) View() tea.View {
	return tea.NewView(fmt.Sprintf("%s\n\nPress Ctrl+C to exit", strings.Join(m.repos, "\n")))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}
