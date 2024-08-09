package cmd

import (
	"github.com/spf13/cobra"
)

func InitNowPlayingCommand() *cobra.Command {
	// var podcastName string
	// var raw bool
	nowPlayingCommand := &cobra.Command{
		Use:     "nowplaying",
		Short:   "Show the podcast episode that is currently being played",
		Long:    "Show the podcast episode that is currently being played",
		Aliases: []string{"nowPlaying", "now-playing", "current"},
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	// nowPlayingCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	// nowPlayingCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return nowPlayingCommand
}
