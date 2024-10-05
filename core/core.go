package core

import (
	"fmt"
	"os"
	"runtime"

	"github.com/TylerBrock/colorjson"
	"github.com/creack/pty"
	"github.com/fatih/color"
	"github.com/mattn/go-isatty"
	"github.com/nsf/termbox-go"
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

func GetTerminalSize() (width int, height int, err error) {
	cols := 80
	rows := 24

	OperatingSystem := runtime.GOOS
	switch OperatingSystem {
	case "windows":
		if err := termbox.Init(); err != nil {
			panic(err)
		}
		w, h := termbox.Size()
		termbox.Close()
		return w, h, nil
	default:
		if isatty.IsTerminal(os.Stdout.Fd()) {
			if rows, cols, err = pty.Getsize(os.Stdout); err != nil {
				return -1, -1, fmt.Errorf("failed to get the terminal size: %v", err)
			}
		}
	}
	return rows, cols, nil
}
