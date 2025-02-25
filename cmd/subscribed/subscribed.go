package subscribed

import (
	"github.com/spf13/cobra"
)

func InitSubscribedCommand() *cobra.Command {
	savedCmd := &cobra.Command{
		Use:     "sub",
		Short:   "Manage saved podcasts",
		Long:    "Manage saved podcasts",
		Aliases: []string{"subscribed"},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	savedCmd.AddCommand(InitRemoveCommand())
	savedCmd.AddCommand(InitAddCommand())
	savedCmd.AddCommand(InitListCommand())

	return savedCmd
}
