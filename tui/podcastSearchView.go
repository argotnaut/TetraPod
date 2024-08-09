package tui

// import (
// 	"fmt"
// 	"log"

// 	"github.com/charmbracelet/bubbles/list"
// 	tea "github.com/charmbracelet/bubbletea"
// 	"golang.org/x/term"
// )

// func GetPodcastSearchViewModel(items []list.Item) PodcastSearchViewModel {
// 	m := LinearContainerModel{}
// 	m.SetDirection(HORIZONTAL)
// 	podcastList := PodcastList{}
// 	m.ChildComponents = append(
// 		m.ChildComponents,
// 		ChildComponent{
// 			Model:        podcastList.InitPodcastaList(items),
// 			Behavior:     BOUNDED,
// 			TargetWidth:  50,
// 			TargetHeight: 100,
// 		},
// 		// ChildComponent{
// 		// 	Model:        GetTextAreaModel(GetImage("https://image.simplecastcdn.com/images/0838eec6-85d9-4e04-824b-d59d3798a659/600ab59b-1833-4e5d-b757-50cf27a52b8c/3000x3000/adventure-zone-the-season-8-versus-dracula.jpg?aid=rss_feed")),
// 		// 	Behavior:     BOUNDED,
// 		// 	TargetWidth:  80,
// 		// 	TargetHeight: 100,
// 		// },
// 	)
// 	terminalWidth, terminalHeight, err := term.GetSize(0)
// 	if err != nil {
// 		log.Fatalln("There was an issue trying to get the terminal size: %s\n", err.Error())
// 	}
// 	m.ResizeChildComponents(tea.WindowSizeMsg{
// 		Width:  terminalWidth,
// 		Height: terminalHeight,
// 	})
// 	return m
// }

// type PodcastSearchViewModel struct {

// }

// func (m PodcastSearchViewModel) Init() tea.Cmd {
// 	return nil
// }

// func (m PodcastSearchViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
// 	return m, nil
// }

// func (m PodcastSearchViewModel) View() string {
// 	return m.message
// }
