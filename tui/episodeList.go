package tui

import (
	"fmt"
	"io"
	"pod/pod/core"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/exp/term/ansi"
	"github.com/k3a/html2text"
)

type EpisodeItemDelegate struct {
	ShowDescription bool
	Styles          list.DefaultItemStyles
	UpdateFunc      func(tea.Msg, *tea.Model) tea.Cmd
	ShortHelpFunc   func() []key.Binding
	FullHelpFunc    func() [][]key.Binding
	height          int
	spacing         int
}

func (d EpisodeItemDelegate) Height() int                             { return d.height }
func (d EpisodeItemDelegate) Spacing() int                            { return d.spacing }
func (d EpisodeItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d EpisodeItemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	var (
		title, desc  string
		matchedRunes []int
		s            = &d.Styles
	)
	const (
		bullet   = "•"
		ellipsis = "…"
	)

	if i, ok := item.(core.Episode); ok {
		title = i.Title()
		desc = html2text.HTML2Text(i.Description())
	} else {
		return
	}

	if m.Width() <= 0 {
		// short-circuit
		return
	}

	// Prevent text from exceeding list width
	textWidth := m.Width() - s.NormalTitle.GetPaddingLeft() - s.NormalTitle.GetPaddingRight()
	title = ansi.Truncate(title, textWidth, ellipsis)
	if d.ShowDescription {
		var lines []string
		for i, line := range strings.Split(desc, "\r\n") {
			if i >= d.height-1 {
				break
			}
			lines = append(lines, ansi.Truncate(line, textWidth, ellipsis))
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
		// Show expanded description
		if i, ok := item.(core.Episode); ok {
			desc = html2text.HTML2Text(i.Description())
			desc = strings.ReplaceAll(desc, "\r\n", "\n")
			tam := GetTextAreaModel(
				desc,
			)
			tam.SetWidth(textWidth)
			tam.SetHeight(min(5, lipgloss.Height(desc)))
			desc = tam.View()
		}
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

func NewEpisodeItemDelegate() EpisodeItemDelegate {
	return EpisodeItemDelegate{
		ShowDescription: true,
		Styles:          list.NewDefaultItemStyles(),
		height:          2,
		spacing:         1,
	}
}

type EpisodeList struct {
	list list.Model
}

func (m *EpisodeList) GetList() *list.Model {
	return &(m.list)
}

func (m *EpisodeList) CurrentIndex() int {
	return m.list.Index()
}

func (m *EpisodeList) InitEpisodeList(items []list.Item) {
	m.list = list.New(items, list.NewDefaultDelegate(), 50, 50)
	delegate := NewEpisodeItemDelegate()
	m.list.SetDelegate(delegate)
	m.list.Title = "Episodes"
}

func (m EpisodeList) Init() tea.Cmd {
	return nil
}

func (m EpisodeList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m EpisodeList) View() string {
	return docStyle.Render(m.list.View())
}
