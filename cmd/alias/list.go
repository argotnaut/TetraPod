package alias

import (
	"pod/pod/core"
	"pod/pod/tui"
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	"github.com/spf13/cobra"
)

func printTableFromAliases(h *core.ConfigHandler) {
	rows := make([]table.Row, len(h.Aliases))

	counter := 0
	for k, v := range h.Aliases {
		rows[counter] = []string{k, v}
		counter++
	}

	columns := []table.Column{
		{Title: "KEY", Width: 15},
		{Title: "VALUE", Width: 25},
	}

	tui.PrintTableView(columns, rows)
}

func InitListAliasesCommand() *cobra.Command {
	listAliasesCmd := &cobra.Command{
		Use:     "list",
		Short:   "List all saved aliases",
		Long:    "List all saved aliases",
		Aliases: []string{"ls"},
		Run: func(cmd *cobra.Command, args []string) {
			handler, err := (&core.ConfigHandler{}).Init()
			if err != nil {
				panic(err)
			}

			showKeys, err := cmd.Flags().GetBool("keys")
			if err != nil {
				panic(err)
			}

			if showKeys {
				for k := range handler.Aliases {
					fmt.Println("@" + k)
				}
			} else {
				printTableFromAliases(handler)
			}

		},
	}
	listAliasesCmd.Flags().BoolP("keys", "k", false, "Prints just the keys of the alias table")

	return listAliasesCmd
}
