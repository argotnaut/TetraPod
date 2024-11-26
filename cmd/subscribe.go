package cmd

import (
	"pod/pod/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

func InitSubscribeCommand() *cobra.Command {
	// var podcastName string
	// var raw bool
	subscribeCommand := &cobra.Command{
		Use:     "subscribe",
		Short:   "Subscribe to the given podcast",
		Long:    "Subscribe to the given podcast",
		Aliases: []string{"sub"},
		Run: func(cmd *cobra.Command, args []string) {
			podcastInfoViewModel := tui.LinearContainerModel{}
			podcastInfoViewModel.SetDirection(tui.HORIZONTAL)
			color1 := lipgloss.NewStyle().Background(lipgloss.Color("85"))
			color2 := lipgloss.NewStyle().Background(lipgloss.Color("245"))
			color3 := lipgloss.NewStyle().Background(lipgloss.Color("135"))
			podcastInfoViewModel.ChildComponents = append(
				podcastInfoViewModel.ChildComponents,
				tui.ChildComponent{
					Model: tui.GetPlaceholderModel(
						&color1,
						nil,
						nil,
						nil,
					),
					MinimumWidth:  8,
					MaximumWidth:  16,
					MinimumHeight: 2,
					MaximumHeight: 4,
				},
				tui.ChildComponent{
					Model: tui.GetPlaceholderModel(
						&color2,
						nil,
						nil,
						nil,
					),
					MinimumWidth:  16,
					MaximumWidth:  32,
					MinimumHeight: 4,
					MaximumHeight: 8,
				},
				tui.ChildComponent{
					Model: tui.GetPlaceholderModel(
						&color3,
						nil,
						nil,
						nil,
					),
					MinimumWidth:  32,
					MaximumWidth:  64,
					MinimumHeight: 8,
					MaximumHeight: 16,
				},
			)
			tea.NewProgram(podcastInfoViewModel).Run()
		},
	}

	// subscribeCommand.Flags().StringVarP(&podcastName, "name", "n", "", "Searches for a podcast with the given name")
	// subscribeCommand.Flags().BoolVarP(&raw, "raw", "r", false, "Displays the raw data")

	return subscribeCommand
}
