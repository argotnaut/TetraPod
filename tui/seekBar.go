package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SeekBarModel struct {
	duration time.Duration
	// NOTE: this will likely be replaced when adding the background audio player
	currentTime time.Duration
	style       lipgloss.Style
	width       int
	height      int
	padding     int
}

func (m SeekBarModel) GetSeekBar(duration time.Duration) SeekBarModel {
	m.duration = duration
	m.currentTime = time.Second * 10
	m.style = lipgloss.DefaultRenderer().NewStyle()
	return m
}

func (m SeekBarModel) WithWidth(width int) SeekBarModel {
	m.width = width
	return m
}

func (m SeekBarModel) WithHeight(height int) SeekBarModel {
	m.height = height
	return m
}

func (m SeekBarModel) WithPadding(padding int) SeekBarModel {
	m.padding = padding
	return m
}

func (m SeekBarModel) Init() tea.Cmd {
	return tickCmd()
}

type tickMsg time.Duration

func (m SeekBarModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m, tea.Quit

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		if m.currentTime >= m.duration {
			m.currentTime = m.duration
			return m, nil
		} else {
			m.currentTime += time.Duration(msg)
			return m, tickCmd()
		}
	default:
		return m, tickCmd()
	}
}

func (m SeekBarModel) View() string {
	pad := strings.Repeat(" ", m.padding)
	seekBarWidth := m.width - m.padding*2
	playedPercent := float64(m.currentTime) / float64(m.duration)
	currentTimeString := m.currentTime.String()
	durationString := (max(0, m.duration-m.currentTime)).String()
	playedSectionLength := int(float64(seekBarWidth) * playedPercent)
	spaceBetween := strings.Repeat(
		" ",
		seekBarWidth-len(currentTimeString)-len(durationString),
	)
	seekBarString := currentTimeString + spaceBetween + durationString
	playedSection := seekBarString[:playedSectionLength]
	unplayedSection := seekBarString[playedSectionLength:]
	return "\n" + pad +
		m.style.Reverse(true).Render(playedSection) +
		m.style.Render(unplayedSection) +
		pad + "\n"
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(time.Second)
	})
}
