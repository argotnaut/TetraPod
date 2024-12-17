package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, I love %s!", r.URL.Path[1:])
}
func checkExpire() {
	for {
		// do some job
		fmt.Println(time.Now().UTC())
		time.Sleep(time.Second)
	}
}

func InitNowPlayingCommand() *cobra.Command {
	nowPlayingCommand := &cobra.Command{
		Use:     "nowplaying",
		Short:   "Show the podcast episode that is currently being played",
		Long:    "Show the podcast episode that is currently being played",
		Aliases: []string{"nowPlaying", "now-playing", "now"},
		Run: func(cmd *cobra.Command, args []string) {
			go checkExpire()
			http.HandleFunc("/", handler) // http://127.0.0.1:8080/Go
			http.ListenAndServe("127.0.0.1:8080", nil)
		},
	}

	return nowPlayingCommand
}
