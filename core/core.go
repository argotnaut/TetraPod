package core

import (
	"github.com/TylerBrock/colorjson"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func GetValueAliasWithHandler(value string, h *ConfigHandler) (string, error) {
	if len(value) <= 0 {
		return "", nil
	}
	if value[0] == '@' {
		return h.ReadAlias(value[1:])
	}

	return value, nil
}

func AddFlagWithDefaults(command *cobra.Command, name string, shorthand string, value string, usage string, defaults []string) {
	command.Flags().StringP(name, shorthand, value, usage)
	command.RegisterFlagCompletionFunc(name, func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return defaults, cobra.ShellCompDirectiveDefault
	})
}

func GetColorJSONFormatter() *colorjson.Formatter {
	f := colorjson.NewFormatter()
	f.Indent = 2
	f.KeyColor.DisableColor()
	f.StringColor = color.New(color.Attribute(93))
	f.BoolColor = color.New(color.Attribute(96))
	f.NumberColor = color.New(color.Attribute(95))
	return f
}
