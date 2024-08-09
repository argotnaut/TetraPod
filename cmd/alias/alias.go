package alias

import (
	"github.com/spf13/cobra"
)

func InitAliasCommand() *cobra.Command {
	aliasCmd := &cobra.Command{
		Use:     "alias",
		Aliases: []string{"aliases"},
		Short:   "Manage aliases",
		Long:    "Manage aliases",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	aliasCmd.AddCommand(InitDeleteCommand())
	aliasCmd.AddCommand(InitSetCommand())
	aliasCmd.AddCommand(InitListAliasesCommand())

	return aliasCmd
}
