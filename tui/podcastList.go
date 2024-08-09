package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/exp/term/ansi"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type PodcastItem struct {
	TrackName string
	FeedUrl   string
	Art       string
	Genre     string
}

func (i PodcastItem) Title() string       { return i.TrackName }
func (i PodcastItem) Description() string { return i.FeedUrl }
func (i PodcastItem) FilterValue() string { return i.TrackName }

type PodcastItemDelegate struct {
	ShowDescription bool
	Styles          list.DefaultItemStyles
	UpdateFunc      func(tea.Msg, *tea.Model) tea.Cmd
	ShortHelpFunc   func() []key.Binding
	FullHelpFunc    func() [][]key.Binding
	height          int
	spacing         int
}

func (d PodcastItemDelegate) Height() int                             { return 1 }
func (d PodcastItemDelegate) Spacing() int                            { return 0 }
func (d PodcastItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d PodcastItemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	var (
		title, desc  string
		matchedRunes []int
		s            = &d.Styles
	)
	const (
		bullet   = "•"
		ellipsis = "…"
	)

	if i, ok := item.(PodcastItem); ok {
		title = i.Title()
		desc = i.Description()
	} else {
		return
	}

	if m.Width() <= 0 {
		// short-circuit
		return
	}

	// Prevent text from exceeding list width
	textwidth := m.Width() - s.NormalTitle.GetPaddingLeft() - s.NormalTitle.GetPaddingRight()
	title = ansi.Truncate(title, textwidth, ellipsis)
	if d.ShowDescription {
		var lines []string
		for i, line := range strings.Split(desc, "\n") {
			if i >= d.height-1 {
				break
			}
			lines = append(lines, ansi.Truncate(line, textwidth, ellipsis))
		}
		desc = strings.Join(lines, "\n")
	}

	// Conditions
	var (
		isSelected  = index == m.Index()
		emptyFilter = m.FilterState() == list.Filtering && m.FilterValue() == ""
		isFiltered  = m.FilterState() == list.Filtering || m.FilterState() == list.FilterApplied
	)

	if isFiltered && index < len(m.VisibleItems()) { // m.VisibleItems() should be equivalent to m.filteredItems here
		// Get indices of matched characters
		matchedRunes = m.MatchesForItem(index)
	}

	output := ""

	if emptyFilter {
		title = s.DimmedTitle.Render(title)
		desc = s.DimmedDesc.Render(desc)
		output += title
	} else if isSelected && m.FilterState() != list.Filtering {
		if isFiltered {
			// Highlight matches
			unmatched := s.SelectedTitle.Inline(true)
			matched := unmatched.Inherit(s.FilterMatch)
			title = lipgloss.StyleRunes(title, matchedRunes, matched, unmatched)
		}
		title = s.SelectedTitle.Render(title)
		desc = s.SelectedDesc.Render(desc)
		output += title
	} else {
		if isFiltered {
			// Highlight matches
			unmatched := s.NormalTitle.Inline(true)
			matched := unmatched.Inherit(s.FilterMatch)
			title = lipgloss.StyleRunes(title, matchedRunes, matched, unmatched)
		}
		title = s.NormalTitle.Render(title)
		desc = s.NormalDesc.Render(desc)
		output += title
	}

	if d.ShowDescription {
		output += "\n" + desc // + "\n" + genre
	}
	fmt.Fprintf(w, "%s", (output))
}

func NewPodcastItemDelegate() PodcastItemDelegate {
	return PodcastItemDelegate{
		ShowDescription: true,
		Styles:          list.NewDefaultItemStyles(),
		height:          2,
		spacing:         1,
	}
}

type PodcastList struct {
	list   list.Model
	choice string
}

func (m PodcastList) InitPodcastaList(items []list.Item) tea.Model {
	m.list = list.New(items, list.NewDefaultDelegate(), 0, 0)
	delegate := NewPodcastItemDelegate()
	m.list.SetDelegate(&delegate)
	m.list.Title = "Podcasts"
	return m
}

func (m PodcastList) Init() tea.Cmd {
	return nil
}

func (m PodcastList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		titleHeight := lipgloss.Height(m.list.Styles.TitleBar.Render(m.list.Title))
		statusBarHeight := lipgloss.Height(m.list.Styles.StatusBar.Render(""))
		helpHeight := lipgloss.Height(m.list.Styles.HelpStyle.Render(m.list.Help.View(m.list)))
		m.list.SetSize(
			msg.Width-h,
			msg.Height-v-titleHeight-statusBarHeight-helpHeight,
		)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m PodcastList) View() string {
	return docStyle.Render(m.list.View())
}
