package tui

import (
	"log"
	"pod/pod/core"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/mmcdole/gofeed"
	"golang.org/x/term"
)

type PodcastViewModel struct {
	image           string
	feed            gofeed.Feed
	linearContainer LinearContainerModel
}

func (m *PodcastViewModel) GetPodcastViewModel(item PodcastItem) *PodcastViewModel {
	m.image = item.Art
	feed, err := core.GetPodcastFeed(item.FeedUrl)
	if err != nil {
		log.Fatalln(err.Error())
	}
	m.feed = feed

	podcastInfoViewModel := LinearContainerModel{}
	podcastInfoViewModel.SetDirection(VERTICAL)
	imageView := GetImageViewModel(m.feed.Image.URL, nil)
	podcastInfoViewModel.ChildComponents = append(
		podcastInfoViewModel.ChildComponents,
		ChildComponent{
			Model:        imageView,
			Behavior:     BOUNDED,
			TargetWidth:  imageView.currentDimensions.width,
			TargetHeight: imageView.currentDimensions.height,
		},
		// ChildComponent{
		// 	Model:        GetTextAreaModel(m.feed.Description).WithWrapDimensions(80, 50),
		// 	Behavior:     BOUNDED,
		// 	TargetWidth:  80,
		// 	TargetHeight: 50,
		// },
	)

	episodesList := EpisodeList{}.InitEpisodeList(core.GetListItemsFromFeed(m.feed))

	m.linearContainer = LinearContainerModel{}
	m.linearContainer.SetDirection(HORIZONTAL)
	m.linearContainer.ChildComponents = append(
		m.linearContainer.ChildComponents,
		ChildComponent{
			Model:        podcastInfoViewModel,
			Behavior:     BOUNDED,
			TargetWidth:  imageView.currentDimensions.width,
			TargetHeight: imageView.currentDimensions.height,
		},
		ChildComponent{
			Model:        episodesList,
			Behavior:     FILL,
			TargetWidth:  80,
			TargetHeight: 80,
		},
	)
	terminalWidth, terminalHeight, err := term.GetSize(0)
	if err != nil {
		log.Fatalf("there was an issue trying to get the terminal size: %s\n", err.Error())
	}
	m.linearContainer.ResizeChildComponents(tea.WindowSizeMsg{
		Width:  terminalWidth,
		Height: terminalHeight,
	})
	return m
}

func (m PodcastViewModel) Init() tea.Cmd {
	return nil
}

func (m PodcastViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			cmd := func() tea.Msg { return navstack.PopNavigation{} }
			return m, cmd
		case "tab":
			// play this episode and show the nowplaying view
		}
	}
	newLC, cmd := m.linearContainer.Update(msg)
	m.linearContainer = newLC.(LinearContainerModel)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m PodcastViewModel) View() string {
	return "\n" + m.linearContainer.View()
}
