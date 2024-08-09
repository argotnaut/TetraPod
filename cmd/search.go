package cmd

import (
	"encoding/json"
	"fmt"
	"pod/pod/core"
	"pod/pod/tui"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

func InitSearchCommand() *cobra.Command {
	var podcastName string
	var raw bool
	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Search the Itunes API for a given podcast",
		Long:  "Search the Itunes API for a given podcast",
		Run: func(cmd *cobra.Command, args []string) {
			if podcastName == "" && len(args) > 0 {
				podcastName = string(args[0])
			}
			searchResponse := core.SearchPodcasts(map[string]string{
				"term":  podcastName,
				"media": "podcast",
			})

			if raw {
				output, _ := json.MarshalIndent(searchResponse, "", "\t")
				fmt.Println(string(output))
				return
			}

			var items []list.Item
			scaleDivisor := 12
			for i := 0; i < len(searchResponse.Results); i++ {
				items = append(items, tui.PodcastItem{
					TrackName: searchResponse.Results[i].TrackName,
					FeedUrl:   searchResponse.Results[i].FeedUrl,
					Art:       tui.GetImage(searchResponse.Results[i].ArtworkUrl30, &scaleDivisor),
					Genre:     searchResponse.Results[i].PrimaryGenreName,
				})
			}

			// m := tui.LinearContainerModel{}
			// m.SetDirection(tui.HORIZONTAL)
			// podcastList := tui.PodcastList{}
			// m.ChildComponents = append(
			// 	m.ChildComponents,
			// 	tui.ChildComponent{
			// 		Model:        podcastList.InitPodcastaList(items),
			// 		Behavior:     tui.BOUNDED,
			// 		TargetWidth:  50,
			// 		TargetHeight: 100,
			// 	},
			// 	tui.ChildComponent{
			// 		Model:        tui.GetTextAreaModel(tui.GetImage("https://image.simplecastcdn.com/images/0838eec6-85d9-4e04-824b-d59d3798a659/600ab59b-1833-4e5d-b757-50cf27a52b8c/3000x3000/adventure-zone-the-season-8-versus-dracula.jpg?aid=rss_feed")),
			// 		Behavior:     tui.BOUNDED,
			// 		TargetWidth:  80,
			// 		TargetHeight: 100,
			// 	},
			// )
			// terminalWidth, terminalHeight, err := term.GetSize(0)
			// if err != nil {
			// 	fmt.Printf("There was an issue trying to get the terminal size: %s\n", err.Error())
			// 	return
			// }
			// m.ResizeChildComponents(tea.WindowSizeMsg{
			// 	Width:  terminalWidth,
			// 	Height: terminalHeight,
			// })
			m := tui.PodcastList{}.InitPodcastaList(items)
			tea.NewProgram(m).Run()
		},
	}

	searchCmd.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	searchCmd.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return searchCmd
}
