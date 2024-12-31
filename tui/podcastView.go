package tui

import (
	"log"
	"pod/pod/core"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/kevm/bubbleo/utils"
	"github.com/mmcdole/gofeed"
)

type PodcastViewModel struct {
	feed            gofeed.Feed
	linearContainer LinearContainerModel
	episodeList     EpisodeList
}

func (m *PodcastViewModel) GetPodcastViewModel(item PodcastItem) *PodcastViewModel {
	feed, err := core.GetPodcastFeed(item.FeedUrl)
	if err != nil {
		log.Fatalln(err.Error())
	}
	m.feed = feed

	podcastInfoViewModel := LinearContainerModel{}
	podcastInfoViewModel.SetDirection(VERTICAL)
	imageView := GetImageViewModel(m.feed.Image.URL, nil)

	newEpisodeList := EpisodeList{}
	newEpisodeList.InitEpisodeList(core.GetListItemsFromFeed(m.feed))
	m.episodeList = newEpisodeList

	m.linearContainer = LinearContainerModel{}
	m.linearContainer.SetDirection(HORIZONTAL)
	m.linearContainer.ChildComponents = append(
		m.linearContainer.ChildComponents,
		ChildComponent{
			Model:         imageView,
			MaximumWidth:  imageView.currentDimensions.width,
			MaximumHeight: imageView.currentDimensions.height,
			MinimumWidth:  20,
			MinimumHeight: 10,
		},
		ChildComponent{
			Model:         m.episodeList,
			MaximumWidth:  80,
			MaximumHeight: 40,
			MinimumWidth:  40,
			MinimumHeight: 10,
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

func (m PodcastViewModel) Init() tea.Cmd {
	return m.linearContainer.Init()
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
			// cmds = append(cmds, cmd)
			// rows, cols, err := core.GetTerminalSize()
			// if err == nil {
			// 	// If we can get the terminal size, send it to the view that's about
			// 	// to be revealed when this one gets popped off the stack. That way, if
			// 	// the terminal changed size while it was occluded, it can adjust
			// 	resizeCmd := func() tea.Msg {
			// 		return tea.WindowSizeMsg{
			// 			Width:  cols,
			// 			Height: rows,
			// 		}
			// 	}
			// 	cmds = append(cmds, resizeCmd)
			// }
			return m, cmd //tea.Sequence(cmds...)
		case "tab":
			// play this episode and show the nowplaying view
			selectedItem := m.episodeList.GetList().SelectedItem()
			if selectedItem != nil {
				nowPlayingViewModel := NowPlayingViewModel{}
				selectedEpisode := m.feed.Items[(m.episodeList.list.Index())]
				navStackItem := navstack.NavigationItem{
					Title: strings.ReplaceAll(selectedItem.(core.Episode).Title(), "\n", ""),
					Model: nowPlayingViewModel.GetNowPlayingViewModel(*selectedEpisode, &m.feed.Image.URL),
				}
				cmd := utils.Cmdize(navstack.PushNavigation{Item: navStackItem})
				cmds = append(cmds, cmd)
			}
		}
	}

	// Update the episode list
	var newList tea.Model
	newList, cmd := m.episodeList.Update(msg)
	newListModel, _ := newList.(EpisodeList)
	m.episodeList = newListModel
	cmds = append(cmds, cmd)

	// Update the rest of the view
	newLC, cmd := m.linearContainer.Update(msg)
	m.linearContainer = newLC.(LinearContainerModel)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m PodcastViewModel) View() string {
	return "\n" + m.linearContainer.View()
}
