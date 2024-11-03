package core

import (
	"pod/pod/core/models"
)

type CurrentDefaults struct {
	NowPlayingPodcast models.Podcast `toml:"nowPlayingPodcast"` // The podcast that is currently being played
	CurrentPosition   int            `toml:"currentPosition"`              // The position (in milliseconds) in the currently playing podcast
}

func GetDefaultCurrentDefaults() CurrentDefaults {
	return CurrentDefaults{
		NowPlayingPodcast: models.Podcast{},
		CurrentPosition:   0,
	}
}
