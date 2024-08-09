package tui

import (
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
}

func (m textAreaModel) Init() tea.Cmd {
	return nil
}

func (m textAreaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m textAreaModel) View() string {
	return m.message
}
