package models

import "time"

type Podcast struct {
	Title       string    `toml:"title"`
	Description string    `toml:"description"`
	FeedUrl     string    `toml:"feedUrl"`
	Updated     time.Time `toml:"Updated"`
	ImageUrl    string    `toml:"imageUrl"`
}
