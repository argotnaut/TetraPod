package subscribed

import (
	"fmt"
	"pod/pod/core"

	"github.com/spf13/cobra"
)

func InitRemoveCommand() *cobra.Command {
	removeCmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove a saved podcast from the list of saved podcasts",
		Long:  "Remove a saved podcast from the list of saved podcasts",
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

	return removeCmd
}
