package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"pod/pod/core"
	"pod/pod/core/models"
	"pod/pod/tui"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/spf13/cobra"
)

func InitSearchCommand() *cobra.Command {
	var podcastName string
	var feedLink string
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
			for i := 0; i < len(searchResponse.Results); i++ {
				items = append(items, tui.PodcastItem{
					TrackName: searchResponse.Results[i].TrackName,
					FeedUrl:   searchResponse.Results[i].FeedUrl,
				})
			}

			s := tui.NewNavShell()
			s.Breadcrumb.Styles.Delimiter = " 🦎 "

			if feedLink != "" {
				feed, err := core.GetFeedFromURL(feedLink)
				if err != nil {
					log.Fatalf("Error getting feed info from the url '%s': %+v", feedLink, err)
				}
				podcast := (&models.Podcast{}).FromFeed(*feed)
				newPodcastViewModel := tui.PodcastViewModel{}
				item := navstack.NavigationItem{
					Title: podcast.Title,
					Model: newPodcastViewModel.GetPodcastViewModel(tui.PodcastItem{
						TrackName: podcast.Title,
						FeedUrl:   podcast.FeedUrl,
					}),
				}
				s.Navstack.Push(item)
			} else {
				s.Navstack.Push(navstack.NavigationItem{Model: tui.GetPodcastSearchViewModel(items), Title: "Podcasts"})
			}
			tea.NewProgram(s, tea.WithAltScreen()).Run()
		},
	}

	searchCmd.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	searchCmd.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")
	searchCmd.Flags().StringVarP(&feedLink, "url", "u", "", "Displays the feed from the given URL")

	return searchCmd
}
