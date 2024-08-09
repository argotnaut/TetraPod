package alias

import (
	"pod/pod/core"
	"fmt"

	"github.com/spf13/cobra"
)

func InitSetCommand() *cobra.Command {
	setCmd := &cobra.Command{
		Use:                "set",
		Short:              "Set an alias for a frequently used value",
		Long:               "Set an alias for a frequently used value",
		Args:               cobra.ExactArgs(2),
		DisableFlagParsing: true,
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

			err = handler.WriteAlias(args[0], args[1])
			if err != nil {
				panic(err)
			}
			fmt.Printf("Saved alias %s for value %s\n", args[0], args[1])
		},
	}
	return setCmd
}
