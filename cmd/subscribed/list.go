package subscribed

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"pod/pod/core"
	"pod/pod/core/models"
	"pod/pod/tui"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/spf13/cobra"
)

type rawOutput struct {
	Podcasts []models.Podcast
}

func InitListCommand() *cobra.Command {
	var raw bool
	listCmd := &cobra.Command{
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
			if raw {
				podcasts := []models.Podcast{}
				var title string
				var description string
				var feedUrl string
				var updated string
				var imageUrl string
				for rows.Next() {
					rows.Scan(
						&title,
						&description,
						&feedUrl,
						&updated,
						&imageUrl,
					)
					podcasts = append(podcasts, models.Podcast{
						Title:       title,
						Description: description,
						FeedUrl:     feedUrl,
						Updated:     updated,
						ImageUrl:    imageUrl,
					})
				}
				outputData := rawOutput{
					Podcasts: podcasts,
				}
				var intermediateInterface map[string]interface{}
				intermediateBytes, _ := json.Marshal(outputData)
				json.Unmarshal(intermediateBytes, &intermediateInterface)
				formatter := core.GetColorJSONFormatter()
				output, err := formatter.Marshal(intermediateInterface)
				if err != nil {
					log.Fatalf("Error printing the podcasts JSON: %e\n", err)
				}
				fmt.Println(string(output))
			} else {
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
				s.Navstack.Push(navstack.NavigationItem{
					Model: tui.GetPodcastSearchViewModel(podcasts),
					Title: "Saved Podcasts",
				})
				tea.NewProgram(s, tea.WithAltScreen()).Run()
			}
		},
	}
	listCmd.Flags().BoolVarP(&raw, "raw", "r", false, "")
	return listCmd
}
