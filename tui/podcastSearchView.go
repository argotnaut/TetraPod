package tui

import (
	"log"
	"pod/pod/core"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

type PodcastSearchViewModel struct {
	podcastsList          PodcastList
	individualPodcastView *LinearContainerModel
}

func GetPodcastSearchViewModel(items []list.Item) PodcastSearchViewModel {
	podcastsList := PodcastList{}
	return PodcastSearchViewModel{
		podcastsList: podcastsList.InitPodcastList(items).(PodcastList),
	}
}

func (m PodcastSearchViewModel) InitIndividualPodcastView() *LinearContainerModel {
	selectedItem := m.podcastsList.list.SelectedItem()
	if selectedItem == nil {
		log.Fatalln("there was no podcast selected")
	}
	feed, err := core.GetPodcastFeed(selectedItem.(PodcastItem).FeedUrl)
	if err != nil {
		log.Fatalln(err.Error())
	}
	individualPodcastViewModel := LinearContainerModel{}
	individualPodcastViewModel.SetDirection(HORIZONTAL)
	podcastInfoViewModel := LinearContainerModel{}
	podcastInfoViewModel.SetDirection(VERTICAL)
	podcastInfoViewModel.ChildComponents = append(
		podcastInfoViewModel.ChildComponents,
		ChildComponent{
			Model:        GetTextAreaModel(GetImage(feed.Image.URL, nil)),
			Behavior:     BOUNDED,
			TargetWidth:  80,
			TargetHeight: 80,
		},
		ChildComponent{
			Model:        GetTextAreaModel(feed.Description).WithWrapDimensions(80, 50),
			Behavior:     BOUNDED,
			TargetWidth:  80,
			TargetHeight: 50,
		},
	)

	// items := core.GetListItemsFromFeed(feed)
	// episodesList.list = list.New(items, list.NewDefaultDelegate(), 50, 50)
	// delegate := list.DefaultDelegate{}
	// delegate.Styles = list.NewDefaultItemStyles()
	// episodesList.list.SetDelegate(delegate)
	// episodesList.list.Title = "Episodes"
	episodesList := EpisodeList{}.InitEpisodeList(core.GetListItemsFromFeed(feed))

	individualPodcastViewModel.ChildComponents = append(
		individualPodcastViewModel.ChildComponents,
		ChildComponent{
			Model:        podcastInfoViewModel,
			Behavior:     BOUNDED,
			TargetWidth:  80,
			TargetHeight: 100,
		},
		ChildComponent{
			Model:        episodesList,
			Behavior:     BOUNDED,
			TargetWidth:  100,
			TargetHeight: 100,
		},
	)
	terminalWidth, terminalHeight, err := term.GetSize(0)
	if err != nil {
		log.Fatalln("there was an issue trying to get the terminal size: %s\n", err.Error())
	}
	individualPodcastViewModel.ResizeChildComponents(tea.WindowSizeMsg{
		Width:  terminalWidth,
		Height: terminalHeight,
	})
	return &individualPodcastViewModel
}

func (m PodcastSearchViewModel) Init() tea.Cmd {
	return nil
}

func (m PodcastSearchViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab":
			if m.individualPodcastView != nil {
				m.individualPodcastView = nil
			} else {
				m.individualPodcastView = m.InitIndividualPodcastView()
			}
		}
	}

	if m.individualPodcastView != nil {
		var individualPodcastModel tea.Model
		individualPodcastModel, cmd := m.individualPodcastView.Update(msg)
		linearContainerModel, _ := individualPodcastModel.(LinearContainerModel)
		m.individualPodcastView = &linearContainerModel
		cmds = append(cmds, cmd)
	} else {
		var newList tea.Model
		newList, cmd := m.podcastsList.Update(msg)
		newListModel, _ := newList.(PodcastList)
		m.podcastsList = newListModel
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m PodcastSearchViewModel) View() string {
	if m.individualPodcastView != nil {
		return m.individualPodcastView.View()
	} else {
		return m.podcastsList.View()
	}
}
