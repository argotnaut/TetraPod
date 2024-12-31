package models

import (
	"github.com/mmcdole/gofeed"
)

type Podcast struct {
	Title       string `toml:"title"`
	Description string `toml:"description"`
	FeedUrl     string `toml:"feedUrl"`
	Updated     string `toml:"Updated"`
	ImageUrl    string `toml:"imageUrl"`
}

func (p *Podcast) FromFeed(feed gofeed.Feed) *Podcast {
	p.Title = feed.Title
	p.Description = feed.Description
	p.FeedUrl = feed.FeedLink
	p.Updated = feed.Updated
	p.ImageUrl = feed.Image.URL
	return p
}
