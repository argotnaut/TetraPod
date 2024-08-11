package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"pod/pod/core"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/spf13/cobra"
)

func InitFeedCommand() *cobra.Command {
	var podcastName string
	var feedLink string
	var raw bool
	feedCommand := &cobra.Command{
		Use:   "feed",
		Short: "Show the feed for the given podcast",
		Long:  "Show the feed for the given podcast",
		Run: func(cmd *cobra.Command, args []string) {
			h := core.ConfigHandler{}

			podcastName, err := core.GetValueAliasWithHandler(podcastName, &h)
			if err != nil {
				log.Fatal("There was an error getting the podcast name: " + err.Error())
			}

			var feedLink string
			if podcastName != "" {
				// check the local database for known podcasts with this name
				// if none are found, query the api and use the first value there
				searchResponse := core.SearchPodcasts(map[string]string{
					"term":  podcastName,
					"media": "podcast",
					"limit": "1",
				})
				if searchResponse.ResultCount < 1 {
					log.Fatalln("Unable to find the podcast \"" + podcastName + "\"")
				} else {
					feedLink = searchResponse.Results[0].FeedUrl
				}
			} else {
				feedLink, err = core.GetValueAliasWithHandler(feedLink, &h)
				if err != nil {
					log.Fatalln("There was an error getting the feed link: " + err.Error())
				}
			}
			// toPlay := EnclosedFile{
			// 	Url: "",
			// 	Length: "",
			// 	Type: "",
			// }
			if feedLink != "" {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				fp := gofeed.NewParser()
				feed, _ := fp.ParseURLWithContext(feedLink, ctx)

				var feedJSON gofeed.Feed
				if raw {
					err := json.Unmarshal([]byte(feed.String()), &feedJSON)
					if err != nil {
						log.Fatalln("There was an error converting the feed to JSON" + err.Error())

					}
					fmt.Println(feed.String())
				}
			} else {
				log.Fatalln("You must either provide a podcast name or feed link")
			}
		},
	}

	feedCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Displays a podcast's feed, given the podcast's name, first in the local database, then through the API")
	feedCommand.Flags().StringVarP(&feedLink, "feed", "f", "", "Searches for a podcast with the given name")
	feedCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return feedCommand
}
