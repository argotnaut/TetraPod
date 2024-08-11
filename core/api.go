package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"pod/pod/core/models"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/mmcdole/gofeed"
)

const API = "https://itunes.apple.com/search?"

func SearchPodcasts(terms map[string]string) models.SearchResponse {
	var paramString []string
	for k, v := range terms {
		paramString = append(paramString, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	// fmt.Println(API + strings.Join(paramString, "&"))
	req, err := http.NewRequest(http.MethodPost, API+strings.Join(paramString, "&"), nil)
	if err != nil {
		fmt.Printf("client: could not create request: %s\n", err.Error())
		os.Exit(1)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("client: error making http request: %s\n", err)
		os.Exit(1)
	}
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("client: could not read response body: %s\n", err)
	}
	var searchResponse models.SearchResponse
	err = json.Unmarshal(resBody, &searchResponse)
	if err != nil {
		fmt.Printf("there was an error when unmarshalling the API response: %s\n", err)
	}
	return searchResponse
}

func getDuration(input string) (time.Duration, error) {
	var output time.Duration
	units := []time.Duration{time.Second, time.Minute, time.Hour}
	splitInput := strings.Split(input, ":")
	slices.Reverse(splitInput)
	for i, num := range splitInput {
		count, err := strconv.Atoi(num)
		if err != nil {
			return -1, fmt.Errorf("There was an issue converting " + input + " to a duration")
		}
		output += time.Duration(count) * units[i]
	}
	return output, nil
}

func GetPodcastFeed(feedURL string) (gofeed.Feed, error) {
	if feedURL == "" {
		return gofeed.Feed{}, fmt.Errorf("the feed URL was empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	fp := gofeed.NewParser()
	feed, err := fp.ParseURLWithContext(feedURL, ctx)
	if err != nil {
		return gofeed.Feed{}, fmt.Errorf("there was an issue parsing the feed response")
	}
	return *feed, nil
}

type Episode struct {
	title       string
	description string
	URL         string
	ImageURL    string
	Duration    int
	FileType    string
}

func (i Episode) Title() string       { return i.title }
func (i Episode) Description() string { return i.description }
func (i Episode) FilterValue() string { return i.title }

func GetListItemsFromFeed(feed gofeed.Feed) []list.Item {
	output := []list.Item{}
	for _, item := range feed.Items {
		episode := Episode{
			title:       item.Title,
			description: item.Description,
			ImageURL:    feed.Image.URL,
		}
		if item.Image != nil {
			episode.ImageURL = item.Image.URL
		}
		if len(item.Enclosures) > 0 {
			if len(item.Enclosures) > 0 {
				episode.FileType = item.Enclosures[0].Type
				episode.URL = item.Enclosures[0].URL
			}
			for _, file := range item.Enclosures {
				if strings.Contains(strings.ToLower(file.Type), "audio") {
					episode.FileType = file.Type
					episode.URL = file.URL
				}
			}
			if item.ITunesExt != nil && strings.TrimSpace(item.ITunesExt.Duration) != "" {
				durationTime, err := getDuration(item.ITunesExt.Duration)
				if err != nil {
					log.Println("There was an error parsing the following timestamp: " + item.ITunesExt.Duration)
				} else {
					episode.Duration = int(durationTime.Milliseconds())
				}
			}
		}
		output = append(output, episode)
	}
	return output
}
