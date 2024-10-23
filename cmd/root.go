package cmd

import (
	"fmt"
	"os"
	"pod/pod/cmd/alias"
	"strings"

	"github.com/common-nighthawk/go-figure"
	"github.com/spf13/cobra"
)

const APP_NAME = "pod"

// https://en.wikipedia.org/wiki/ANSI_escape_code
func getFormattedWelcomeMessage(backgroundColor int, foregroundColor int) string {
	background := fmt.Sprintf("\x1b[48:5:%dm", backgroundColor)
	foreground := fmt.Sprintf("\x1b[38:5:%dm", foregroundColor)
	const resetAll = "\x1b[0m"

	lines := figure.NewFigure(APP_NAME, "rectangles", true).Slicify()
	for i := 0; i < len(lines); i++ {
		lines[i] = resetAll + foreground + background + lines[i] + resetAll
	}
	return strings.Join(lines, "\n")
}

// This line is updated automatically by ../.github/workflows/release.yaml
const VERSION = "0.0.0"

var rootCmd = &cobra.Command{
	Use:   APP_NAME,
	Short: APP_NAME + " was generated using the go-cli-template",
	Long:  APP_NAME + " was generated using the go-cli-template",
	Run: func(cmd *cobra.Command, args []string) {
		showVersion, err := cmd.Flags().GetBool("version")
		if err != nil {
			panic(err)
		}
		showWelcome, err := cmd.Flags().GetBool("welcome")
		if err != nil {
			panic(err)
		}

		if showWelcome {
			fmt.Println(getFormattedWelcomeMessage(17, 215))
		}
		if showVersion {
			fmt.Println(VERSION)
		}
		if !showVersion && !showWelcome {
			cmd.Help()
		}
	},
}

func init() {
	rootCmd.AddCommand(alias.InitAliasCommand())
	rootCmd.AddCommand(InitSearchCommand())
	rootCmd.AddCommand(InitFeedCommand())
	rootCmd.AddCommand(InitSubscribeCommand())

	rootCmd.Flags().BoolP("welcome", "w", false, "Prints the "+APP_NAME+" welcome message")
	rootCmd.Flags().BoolP("version", "v", false, "Prints the current version")
	rootCmd.Flags().BoolP("start", "s", false, "Starts the podcast player in a background process")
	rootCmd.Flags().BoolP("stop", "S", false, "Stops the podcast player and kills the background process")
	rootCmd.Flags().BoolP("play", "p", false, "Plays the currently paused podcast")
	rootCmd.Flags().BoolP("pause", "P", false, "Pauses the currently playing podcast")
	rootCmd.Flags().BoolP("toggle", "t", false, "Toggles the play/pause state of the current podcast")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
