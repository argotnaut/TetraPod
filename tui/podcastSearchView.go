package tui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/kevm/bubbleo/utils"
)

type PodcastSearchViewModel struct {
	podcastsList PodcastList
}

func GetPodcastSearchViewModel(items []list.Item) PodcastSearchViewModel {
	podcastsList := PodcastList{}
	return PodcastSearchViewModel{
		podcastsList: podcastsList.InitPodcastList(items).(PodcastList),
	}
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
			selectedItem := m.podcastsList.list.SelectedItem()
			if selectedItem != nil {
				newPodcastViewModel := PodcastViewModel{}
				item := navstack.NavigationItem{
					Title: selectedItem.(PodcastItem).Title(),
					Model: newPodcastViewModel.GetPodcastViewModel(selectedItem.(PodcastItem)),
				}
				cmd := utils.Cmdize(navstack.PushNavigation{Item: item})
				cmds = append(cmds, cmd)
			}
		}
	}

	var newList tea.Model
	newList, cmd := m.podcastsList.Update(msg)
	newListModel, _ := newList.(PodcastList)
	m.podcastsList = newListModel
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m PodcastSearchViewModel) View() string {
	return m.podcastsList.View()
}
