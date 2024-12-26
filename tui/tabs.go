package tui

import (
	"pod/pod/core"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	activeTabBorder = lipgloss.Border{
		Top:         "─",
		Bottom:      " ",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┘",
		BottomRight: "└",
	}

	tabBorder = lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "─",
		BottomRight: "─",
	}

	inactiveTabColor = lipgloss.AdaptiveColor{Light: "#5f62f5", Dark: "#7d7dfa"}
	// inactiveTabColor = lipgloss.AdaptiveColor{Light: "#5f62f5", Dark: "#e89e6d"}
	activeTabColor = lipgloss.AdaptiveColor{Light: "#4745f5", Dark: "#5f5fd7"}
	// activeTabColor = lipgloss.AdaptiveColor{Light: "#EE6FF8", Dark: "#e87d4c"}
	tabStyle = lipgloss.NewStyle().
			Border(tabBorder, true).
			BorderForeground(inactiveTabColor).
			BorderBottomForeground(activeTabColor).
			Padding(0, 1)

	activeTab = tabStyle.
			Border(activeTabBorder, true).
			BorderForeground(activeTabColor)

	tabGap = tabStyle.
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false)
)

type TabChild struct {
	tabName        string
	childComponent ChildComponent
}

type TabsModel struct {
	height int
	width  int

	activeTabIndex     int
	tabChildComponents []TabChild
}

func (m TabsModel) GetTabs(tabChildComponents []TabChild) TabsModel {
	m.tabChildComponents = tabChildComponents
	return m
}

func (m TabsModel) IncrementTabIndex(interval int) int {
	return core.WrapIntUsingMax(
		m.activeTabIndex+interval,
		len(m.tabChildComponents),
	)
}

func (m TabsModel) Init() tea.Cmd {
	return nil
}

func (m TabsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	newMsg := msg
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		newMsg = tea.WindowSizeMsg{
			Height: msg.Height - (lipgloss.Height(m.ViewTabs())),
			Width:  msg.Width,
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.activeTabIndex = m.IncrementTabIndex(1)
			return m, nil
		case "shift+tab":
			m.activeTabIndex = m.IncrementTabIndex(-1)
			return m, nil
		}
	}
	for i := 0; i < len(m.tabChildComponents); i++ {
		model, cmd := m.tabChildComponents[i].childComponent.Model.Update(newMsg)
		m.tabChildComponents[i].childComponent.Model = model
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m TabsModel) ViewTabs() string {
	out := []string{}

	for i, tab := range m.tabChildComponents {
		// Make sure to mark each tab when rendering.
		if i == m.activeTabIndex {
			out = append(out, activeTab.Render(tab.tabName))
		} else {
			out = append(out, tabStyle.Render(tab.tabName))
		}
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, out...)
	gap := tabGap.Render(strings.Repeat(" ", max(0, m.width-lipgloss.Width(row)-2)))
	row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, gap)
	return lipgloss.NewStyle().Padding(0, 1).Render(row)
}

func (m TabsModel) View() string {
	tabs := m.ViewTabs()
	child := m.tabChildComponents[m.activeTabIndex].childComponent.Model.View()
	return lipgloss.JoinVertical(lipgloss.Left, tabs, child)
}
