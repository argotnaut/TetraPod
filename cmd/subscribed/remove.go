package subscribed

import (
	"database/sql"
	"fmt"
	"log"
	"pod/pod/core"
	"pod/pod/core/models"

	"github.com/spf13/cobra"
)

func InitRemoveCommand() *cobra.Command {
	var feedLink string
	removeCmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove a saved podcast from the list of saved podcasts",
		Long:  "Remove a saved podcast from the list of saved podcasts",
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
			// delete podcast data
			ids, err := models.RemovePodcast(sqliteDatabase, feedLink)
			if err != nil {
				log.Fatalf("Error storing podcast: %+v\n", err)
			}
			fmt.Printf("Removed podcast ids: %+v\n", ids)
		},
	}
	removeCmd.Flags().StringVarP(&feedLink, "url", "u", "", "Displays the feed from the given URL")

	return removeCmd
}
