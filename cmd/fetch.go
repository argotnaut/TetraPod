package cmd

import (
	"github.com/spf13/cobra"
)

func InitFetchCommand() *cobra.Command {
	// var podcastName string
	// var raw bool
	fetchCommand := &cobra.Command{
		Use:     "fetch",
		Short:   "Fetch any updates to a podcast feed",
		Long:    "Fetch any updates to a podcast feed",
		Aliases: []string{"fetch"},
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	// fetchCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	// fetchCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return fetchCommand
}
