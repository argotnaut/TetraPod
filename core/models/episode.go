package models

import "time"

type Episode struct {
	Title       string        `toml:"title"`
	Description string        `toml:"description"`
	Subtitle    string        `toml:"subtitle"`
	Published   time.Time     `toml:"published"`
	Guid        string        `toml:"guid"`
	AudioUrl    string        `toml:"audioUrl"`
	Length      time.Duration `toml:"length"`
	ImageUrl    string        `toml:"imageUrl"`
	Played      int           `toml:"played"`
}
