package subscribed

import (
	"database/sql"
	"log"
	"pod/pod/core"
	"pod/pod/tui"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/spf13/cobra"
)

func InitListAliasesCommand() *cobra.Command {
	listAliasesCmd := &cobra.Command{
		Use:     "list",
		Short:   "List all saved podcasts",
		Long:    "List all saved podcasts",
		Aliases: []string{"ls"},
		Run: func(cmd *cobra.Command, args []string) {
			config, err := (&core.ConfigHandler{}).Init()
			if err != nil {
				log.Fatalf("error initializing config handler: %+v\n", err)
			}
			// open database
			podDBFile, err := config.GetDatabaseFile()
			if err != nil {
				log.Fatalln(err)
			}
			sqliteDatabase, err := sql.Open("sqlite", podDBFile)
			if err != nil {
				log.Fatalf("there was an error trying to open the database file: %+v\n", err.Error())
			}
			defer sqliteDatabase.Close()
			// construct basic query
			selectSQL := `SELECT Podcasts.Title, Podcasts.FeedUrl FROM Podcasts`
			rows, err := sqliteDatabase.Query(selectSQL)
			if err != nil {
				log.Fatalln(err.Error())
			}

			podcasts := []list.Item{}
			var title string
			var feedUrl string
			for rows.Next() {
				rows.Scan(
					&title,
					&feedUrl,
				)
				podcasts = append(podcasts, tui.PodcastItem{
					TrackName: title,
					FeedUrl:   feedUrl,
				})
			}
			s := tui.NewNavShell()
			s.Breadcrumb.Styles.Delimiter = " 🦎 "
			s.Navstack.Push(navstack.NavigationItem{
				Model: tui.GetPodcastSearchViewModel(podcasts),
				Title: "Saved Podcasts",
			})
			tea.NewProgram(s, tea.WithAltScreen()).Run()
		},
	}
	listAliasesCmd.Flags().BoolP("keys", "k", false, "Prints just the keys of the alias table")

	return listAliasesCmd
}
