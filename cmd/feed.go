package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"pod/pod/core"
	"strconv"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/spf13/cobra"
)

type Extensions struct {
}

type Image struct {
	Url   string
	Title string
}

type Author struct {
	Name string
}

type EnclosedFile struct {
	Url    string
	Length string
	Type   string
}

type ItunesExtension struct {
	Author      string
	Duration    string
	Explicit    string
	Keywords    string
	Subtitle    string
	Summary     string
	Episode     string
	Season      string
	EpisodeType string
}

type ExtDuration struct {
	Value string //"00:58:11"
}

type Extension struct {
	Itunes ExtDuration
}

type FeedItem struct {
	Title           string
	Description     string
	Content         string
	Link            string
	Links           []string
	Published       string
	PublishedParsed string
	Author          Author
	Authors         []Author
	Guid            string
	Categories      []string
	Enclosures      []EnclosedFile
	ItunesExt       ItunesExtension
	Extensions      Extension
}

type Feed struct {
	Title         string
	Description   string
	FeedLink      string
	UpdatedParsed string
	Author        Author
	Language      string
	Image         Image
	Categories    []string
	Items         []FeedItem
}

func getDuration(input string) (time.Duration, error) {
	// ASSUMPTION: This assumes that the duration is always in the hh:mm:ss format
	splitInput := strings.Split(input, ":")
	hh, err := strconv.Atoi(splitInput[0])
	if err != nil {
		return -1, fmt.Errorf("There was an issue converting " + splitInput[0] + " to an integer")
	}
	mm, err := strconv.Atoi(splitInput[1])
	if err != nil {
		return -1, fmt.Errorf("There was an issue converting " + splitInput[1] + " to an integer")
	}
	ss, err := strconv.Atoi(splitInput[2])
	if err != nil {
		return -1, fmt.Errorf("There was an issue converting " + splitInput[2] + " to an integer")
	}
	return time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute + time.Duration(ss)*time.Second, nil
}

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

				var feedJSON Feed
				if raw {
					err := json.Unmarshal([]byte(feed.String()), &feedJSON)
					if err != nil {
						log.Fatalln("There was an error converting the feed to JSON" + err.Error())

					}
					fmt.Println(feed.String())
				} else {
					for _, item := range feed.Items {
						imageLink := feed.Image.URL
						fmt.Println("Title: " + item.Title)
						fmt.Println("Description: " + item.Description)
						if item.Image != nil {
							imageLink = item.Image.URL
						}
						fmt.Println("Image: " + imageLink)
						var duration int
						if len(item.Enclosures) > 0 {
							for _, file := range item.Enclosures {
								fmt.Println(file.Type)
								fmt.Println(file.URL)
								// get duration from file
							}
							if item.ITunesExt != nil {
								durationTime, err := getDuration(item.ITunesExt.Duration)
								if err != nil {
									log.Println("There was an error parsing the following timestamp: " + item.ITunesExt.Duration)
								} else {
									duration = int(durationTime.Milliseconds())
								}
							}
						}
						fmt.Println(duration)
						fmt.Println()
					}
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
