package core

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/TylerBrock/colorjson"
	"github.com/creack/pty"
	"github.com/fatih/color"
	"github.com/k3a/html2text"
	"github.com/mattn/go-isatty"
	"github.com/mmcdole/gofeed"
	"github.com/nsf/termbox-go"
	"github.com/spf13/cobra"
)

const DURATION_FORMAT = "15:04:05"
const PUBLISHED_TIME_FORMAT = "2006-01-02T15:04:05Z"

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

func StripANSI(str string) string {
	const ansi = "[\u001B\u009B][[\\]()#;?]*(?:(?:(?:[a-zA-Z\\d]*(?:;[a-zA-Z\\d]*)*)?\u0007)|(?:(?:\\d{1,4}(?:;\\d{0,4})*)?[\\dA-PRZcf-ntqry=><~]))"
	return regexp.MustCompile(ansi).ReplaceAllString(str, "")
}

func RawLen(str string) int {
	// NOTE: might be more correct to use lipgloss.Width()
	return len([]rune(str))
}

func StripInvisible(str string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("▄", r) {
			return r
		}
		return -1
	}, str)
}

func NilOr[T any](ptr *T, alt T) T {
	if ptr == nil {
		return alt
	}
	return *ptr
}

func ClampInt(input int, minimum int, maximum int) int {
	return max(minimum, min(input, maximum))
}

func HTML2Text(input string) string {
	return strings.ReplaceAll(html2text.HTML2Text(input), "\r\n", "\n")
}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func WrapIntUsingMax(num int, max int) int {
	return (num%max + max) % max
}

func GetFeedFromURL(feedLink string) (*gofeed.Feed, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	fp := gofeed.NewParser()
	return fp.ParseURLWithContext(feedLink, ctx)
}
