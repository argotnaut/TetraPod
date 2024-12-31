package subscribed

import (
	"github.com/spf13/cobra"
)

func InitSubscribedCommand() *cobra.Command {
	savedCmd := &cobra.Command{
		Use:     "subscribe",
		Short:   "Manage saved podcasts",
		Long:    "Manage saved podcasts",
		Aliases: []string{"sub"},
		Run: func(cmd *cobra.Command, args []string) {
			// show a TUI list of saved podcasts
		},
	}

	savedCmd.AddCommand(InitRemoveCommand())
	savedCmd.AddCommand(InitAddCommand())
	savedCmd.AddCommand(InitListAliasesCommand())

	return savedCmd
}
