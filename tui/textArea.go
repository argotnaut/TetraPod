package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	// // NOTE: In the future, the text wrapping could include marquis functionality
	// // but, for the moment, it resorts to truncating the the string where it overflows
	return lipgloss.DefaultRenderer().NewStyle().
		Width(m.width).
		Height(m.height).
		PaddingLeft(2).
		PaddingBottom(2).
		Align(lipgloss.Left).Render(m.message)
}
