package tui

import (
	"fmt"
	"log"
	"pod/pod/core"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kevm/bubbleo/navstack"
	"github.com/mmcdole/gofeed"
)

type NowPlayingViewModel struct {
	linearContainer LinearContainerModel
	feedImageURL    *string
	episodeInfo     gofeed.Item
}

func (m *NowPlayingViewModel) GetImageURL() (string, error) {
	if m.episodeInfo.Image != nil && m.episodeInfo.Image.URL != "" {
		return m.episodeInfo.Image.URL, nil
	}
	if m.episodeInfo.ITunesExt != nil && m.episodeInfo.ITunesExt.Image != "" {
		return m.episodeInfo.ITunesExt.Image, nil
	}
	if m.feedImageURL != nil && *m.feedImageURL != "" {
		return *m.feedImageURL, nil
	}
	return "", fmt.Errorf("There was no image URL in episode info")
}

func (m *NowPlayingViewModel) GetAudioURL() (string, error) {
	// ASSUME: the enclosed file is actually an audio file
	if len(m.episodeInfo.Enclosures) > 0 {
		return m.episodeInfo.Enclosures[0].URL, nil
	}
	return "", fmt.Errorf("There was no audio file enclosed in the episode info")
}

func (m *NowPlayingViewModel) getDuration() string {
	return m.episodeInfo.ITunesExt.Duration
}

func (m *NowPlayingViewModel) GetNowPlayingViewModel(item gofeed.Item, imageURL *string) *NowPlayingViewModel {
	m.episodeInfo = item
	m.feedImageURL = imageURL
	imgURL, err := m.GetImageURL()
	if err != nil {
		log.Fatalln(err)
	}
	imageView := GetImageViewModel(imgURL, nil)

	episodeInfoViewModel := LinearContainerModel{}
	episodeInfoViewModel.SetDirection(HORIZONTAL)

	episodeInfoViewModel.ChildComponents = append(
		m.linearContainer.ChildComponents,
		ChildComponent{
			Model:         imageView,
			MaximumWidth:  imageView.currentDimensions.width,
			MaximumHeight: imageView.currentDimensions.height,
			MinimumWidth:  20,
			MinimumHeight: 10,
		},
		ChildComponent{
			Model:         GetTextAreaModel(core.HTML2Text(m.episodeInfo.Description)),
			MaximumWidth:  120,
			MaximumHeight: imageView.currentDimensions.height,
			MinimumWidth:  40,
			MinimumHeight: 10,
		},
	)

	color := lipgloss.NewStyle().Background(lipgloss.Color("245"))
	m.linearContainer = LinearContainerModel{}
	m.linearContainer.SetDirection(VERTICAL)
	m.linearContainer.ChildComponents = append(m.linearContainer.ChildComponents,
		ChildComponent{
			Model:         episodeInfoViewModel,
			MaximumWidth:  1000,
			MaximumHeight: 1000,
			MinimumWidth:  1000,
			MinimumHeight: 1000,
		},
		// NOTE: placeholder for audio progress bar
		ChildComponent{
			Model:         GetPlaceholderModel(&color, nil, nil, nil),
			MaximumWidth:  1000,
			MaximumHeight: 3,
			MinimumWidth:  10,
			MinimumHeight: 3,
		},
	)

	terminalWidth, terminalHeight, err := core.GetTerminalSize()
	if err != nil {
		log.Fatalf("there was an issue trying to get the terminal size: %s\n", err.Error())
	}
	m.linearContainer.ResizeChildComponents(tea.WindowSizeMsg{
		Width:  terminalWidth,
		Height: terminalHeight,
	})
	return m
}

func (m NowPlayingViewModel) Init() tea.Cmd {
	return nil
}

func (m NowPlayingViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			cmd := func() tea.Msg { return navstack.PopNavigation{} }
			return m, cmd
		}
	}
	newLC, cmd := m.linearContainer.Update(msg)
	m.linearContainer = newLC.(LinearContainerModel)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m NowPlayingViewModel) View() string {
	return "\n" + m.linearContainer.View()
}
