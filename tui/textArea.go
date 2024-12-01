package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func GetTextAreaModel(message string) textAreaModel {
	m := textAreaModel{
		message: message,
	}
	return m
}

type textAreaModel struct {
	message string
	width   int
	height  int
}

func (m textAreaModel) Init() tea.Cmd {
	return nil
}

func (m textAreaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m textAreaModel) View() string {
	// NOTE: In the future, the text wrapping could include marquis functionality
	// but, for the moment, it resorts to truncating the the string where it overflows
	// the provided dimensions
	lines := []string{}
	for i := 0; i < len(m.message) && len(lines) <= m.height; i += m.width {
		if (i + m.width) > len(m.message) {
			lines = append(lines, m.message[i:])
		} else {
			lines = append(lines, m.message[i:i+m.width])
		}
	}
	return strings.Join(lines, "\n")
}
