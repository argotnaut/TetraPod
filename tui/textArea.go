package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TextAreaModel struct {
	message string
	width   int
	height  int
	// The amount of time to wait before scrolling the
	// marquee (the default value of -1 will prevent scrolling)
	marqueePeriod time.Duration
	// The amount to scroll the text every
	// marqueePeriod (in characters, if scrolling
	// horizontally or lines, if scrolling vertically)
	marqueeScrollAmount int
	scrollIndex         int
	style               lipgloss.Style
}

type scrollMsg struct {
	currentScrollIndex int
}

func GetTextAreaModel(message string) TextAreaModel {
	m := TextAreaModel{
		message:       message,
		marqueePeriod: -1,
	}
	return m
}

func (m *TextAreaModel) SetHeight(height int) {
	m.height = height
}

func (m *TextAreaModel) SetWidth(width int) {
	m.width = width
}

func (m TextAreaModel) WithMarqueePeriod(period time.Duration) TextAreaModel {
	m.marqueePeriod = period
	return m
}

func (m TextAreaModel) WithMarqueeScrollAmount(scrollAmount int) TextAreaModel {
	m.marqueeScrollAmount = scrollAmount
	return m
}

func (m TextAreaModel) WithStyle(style lipgloss.Style) TextAreaModel {
	m.style = style
	return m
}

func (m TextAreaModel) Init() tea.Cmd {
	fullText := m.style.
		Width(m.width).
		Height(m.height).Render(m.message)
	lines := strings.Split(fullText, "\n")
	if len(lines) > m.height {
		return m.scrollCmd()
	}
	return nil
}

func (m TextAreaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case scrollMsg:
		m.scrollIndex = msg.currentScrollIndex % len(m.message)
		return m, m.scrollCmd()
	}
	return m, nil
}

func (m TextAreaModel) View() string {
	fullText := m.style.
		Width(m.width).
		Height(m.height).Render(m.message)
	if m.height > 1 {
		lines := strings.Split(fullText, "\n")
		verticalScrollIndex := m.scrollIndex % len(lines)
		var scrolledLines []string
		scrolledLines = append(scrolledLines, lines[verticalScrollIndex:]...)
		scrolledLines = append(scrolledLines, "", "", "", "")
		scrolledLines = append(scrolledLines, lines[:verticalScrollIndex]...)
		return strings.Join(scrolledLines[:min(len(scrolledLines), m.height)], "\n")
	} else {
		line := strings.ReplaceAll(fullText, "\n", "\t")
		horizontalScrollIndex := m.scrollIndex % len(line)
		return line[horizontalScrollIndex:] + "\t" + line[:horizontalScrollIndex]
	}
}

func (m TextAreaModel) scrollCmd() tea.Cmd {
	return tea.Tick(m.marqueePeriod, func(t time.Time) tea.Msg {
		return scrollMsg{
			currentScrollIndex: m.scrollIndex + m.marqueeScrollAmount,
		}
	})
}
