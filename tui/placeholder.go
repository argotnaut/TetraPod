package tui

import (
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

func GetPlaceholderModel(style *lipgloss.Style) placeholderModel {
	var newStyle lipgloss.Style
	if style == nil {
		// https://en.wikipedia.org/wiki/ANSI_escape_code#8-bit
		newStyle = lipgloss.NewStyle().Background(lipgloss.Color("99"))
	} else {
		newStyle = *style
	}
	terminalWidth, _, err := term.GetSize(0)
	if err != nil {
		panic(err)
	}
	dimensions := Dimensions{
		width:  terminalWidth,
		height: 1,
	}
	m := placeholderModel{
		dimensions:     dimensions,
		wrapDimensions: dimensions,
		style:          newStyle,
	}
	return m
}

type placeholderModel struct {
	wrapDimensions Dimensions
	style          lipgloss.Style
	dimensions     Dimensions
}

func (m placeholderModel) WithWrapDimensions(width int, height int) placeholderModel {
	m.wrapDimensions = Dimensions{
		width:  int(math.Max(1, float64(width))),
		height: int(math.Max(1, float64(height))),
	}
	m.dimensions = m.wrapDimensions
	return m
}

func (m placeholderModel) Init() tea.Cmd {
	return nil
}

func (m placeholderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.dimensions = Dimensions{
			width:  min(m.wrapDimensions.width, msg.Width),
			height: min(m.wrapDimensions.height, msg.Height),
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func paintEnds(s string) string {
	if len(s) == 0 {
		return ""
	} else if len(s) == 1 {
		return "#"
	}

	return "#" + s[1:len(s)-1] + "#"
}

func (m placeholderModel) View() string {
	lines := make([]string, m.dimensions.height)
	for i := range lines {
		lines[i] = strings.Repeat(".", m.dimensions.width)
	}
	if len(lines) > 0 {
		lines[0] = paintEnds(lines[0])
		lines[len(lines)-1] = paintEnds(lines[len(lines)-1])
	}
	outstring := strings.TrimLeft(strings.TrimRight(strings.Join(lines, "\n"), "."), ".")
	return m.style.Render(outstring)
}
