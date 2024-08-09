package cmd

import (
	"github.com/spf13/cobra"
)

func InitSubscribeCommand() *cobra.Command {
	// var podcastName string
	// var raw bool
	subscribeCommand := &cobra.Command{
		Use:     "subscribe",
		Short:   "Subscribe to the given podcast",
		Long:    "Subscribe to the given podcast",
		Aliases: []string{"sub"},
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	// subscribeCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	// subscribeCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return subscribeCommand
}
