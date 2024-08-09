package cmd

import (
	"github.com/spf13/cobra"
)

func InitUnsubscribeCommand() *cobra.Command {
	// var podcastName string
	// var raw bool
	unsubscribeCommand := &cobra.Command{
		Use:     "unsubscribe",
		Short:   "Unsubscribe from the given podcast",
		Long:    "Unsubscribe from the given podcast",
		Aliases: []string{"unsub"},
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	// unsubscribeCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	// unsubscribeCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return unsubscribeCommand
}
