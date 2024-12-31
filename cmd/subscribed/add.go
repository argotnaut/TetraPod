package subscribed

import (
	"database/sql"
	"fmt"
	"log"
	"pod/pod/core"
	"pod/pod/core/models"

	_ "github.com/glebarez/go-sqlite"
	"github.com/spf13/cobra"
)

func InitAddCommand() *cobra.Command {
	var feedLink string
	addCmd := &cobra.Command{
		Use:   "add",
		Short: "Add a saved podcast",
		Long:  "Add a saved podcast",
		Run: func(cmd *cobra.Command, args []string) {
			config, err := (&core.ConfigHandler{}).Init()
			if err != nil {
				log.Fatalf("error initializing config handler: %+v\n", config)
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
			// get podcast feed data
			feed, err := core.GetFeedFromURL(feedLink)
			if err != nil {
				log.Fatalf("Error getting feed info from the url '%s': %+v", feedLink, err)
			}
			// store podcast data
			newPod := (&models.Podcast{}).FromFeed(*feed)
			id, err := models.StorePodcast(sqliteDatabase, *newPod)
			if err != nil {
				log.Fatalf("Error storing podcast: %+v\n", err)
			}
			fmt.Printf("Added podcast %s (id: %d)\n", newPod.Title, id)
		},
	}
	addCmd.Flags().StringVarP(&feedLink, "url", "u", "", "Displays the feed from the given URL")
	return addCmd
}
