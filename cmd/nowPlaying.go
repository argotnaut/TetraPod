package cmd

import (
	"github.com/spf13/cobra"
)

func InitNowPlayingCommand() *cobra.Command {
	nowPlayingCommand := &cobra.Command{
		Use:     "nowplaying",
		Short:   "Show the podcast episode that is currently being played",
		Long:    "Show the podcast episode that is currently being played",
		Aliases: []string{"nowPlaying", "now-playing", "now"},
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	return nowPlayingCommand
}
