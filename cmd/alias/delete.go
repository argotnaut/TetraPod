package alias

import (
	"pod/pod/core"
	"fmt"

	"github.com/spf13/cobra"
)

func InitDeleteCommand() *cobra.Command {
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete alias from a key",
		Long:  "Delete alias from a key",
		Args:  cobra.ExactArgs(1),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) != 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			handler, err := (&core.ConfigHandler{}).Init()
			if err != nil {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}

			keys := make([]string, 0, len(handler.Aliases))
			for k := range handler.Aliases {
				keys = append(keys, k)
			}

			return keys, cobra.ShellCompDirectiveNoFileComp
		},
		Run: func(cmd *cobra.Command, args []string) {
			handler, err := (&core.ConfigHandler{}).Init()
			if err != nil {
				panic(err)
			}

			key := args[0]
			err = handler.DeleteAlias(key)
			if err != nil {
				fmt.Printf("Error deleting alias from '%s': %v\n", key, err)
				return
			}

			fmt.Printf("Deleted alias from %s", key)
		},
	}

	return deleteCmd
}
