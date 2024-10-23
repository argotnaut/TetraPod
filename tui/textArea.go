package tui

import (
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func GetTextAreaModel(message string) textAreaModel {
	m := textAreaModel{
		message: message,
		wrapDimensions: Dimensions{
			width:  math.MaxInt,
			height: 1,
		},
	}
	return m
}

type Dimensions struct {
	width  int
	height int
}

type textAreaModel struct {
	message        string
	wrapDimensions Dimensions
}

func (m textAreaModel) WithWrapDimensions(width int, height int) textAreaModel {
	m.wrapDimensions = Dimensions{
		width:  width,
		height: int(math.Max(1, float64(height))),
	}
	return m
}

func (m textAreaModel) Init() tea.Cmd {
	return nil
}

func (m textAreaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.wrapDimensions = Dimensions{
			width:  min(nilOr(&m.wrapDimensions.width, msg.Width), msg.Width),
			height: msg.Height,
		}
	}
	return m, nil
}

func (m textAreaModel) View() string {
	// NOTE: In the future, the text wrapping could include marquis functionality
	// but, for the moment, it resorts to truncating the the string where it overflows
	// the provided dimensions
	lines := []string{}
	for i := 0; i < len(m.message) && len(lines) <= m.wrapDimensions.height; i += m.wrapDimensions.width {
		if (i + m.wrapDimensions.width) > len(m.message) {
			lines = append(lines, m.message[i:])
		} else {
			lines = append(lines, m.message[i:i+m.wrapDimensions.width])
		}
	}
	return strings.Join(lines, "\n")
}
