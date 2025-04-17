package cmd

import (
	_ "image/png"
	"log"
	"os"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/spf13/cobra"
)

func InitNowPlayingCommand() *cobra.Command {
	nowPlayingCommand := &cobra.Command{
		Use:     "nowplaying",
		Short:   "Show the podcast episode that is currently being played",
		Long:    "Show the podcast episode that is currently being played",
		Aliases: []string{"nowPlaying", "now-playing", "now"},
		Run: func(cmd *cobra.Command, args []string) {
			url, err := cmd.Flags().GetString("url")
			if err != nil {
				log.Panicf("error getting url: %+v\n", err)
			}
			// resp, err := http.Get(url)
			// if err != nil || resp == nil {
			// 	log.Panicf("error getting request: %+v\n", resp)
			// }
			// defer resp.Body.Close()

			// audioFile, err := io.ReadAll(resp.Body)
			// if err != nil {
			// 	log.Panicf("error reading bytes from response: %+v\n", err)
			// }
			// fmt.Printf("read %d bytes from response\n", len(audioFile))
			f, err := os.Open(url)
			if err != nil {
				log.Fatal(err)
			}

			streamer, format, err := mp3.Decode(f)
			if err != nil {
				log.Fatal(err)
			}
			defer streamer.Close()

			speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
			done := make(chan bool)
			speaker.Play(beep.Seq(streamer, beep.Callback(func() {
				done <- true
			})))

			<-done
		},
	}

	nowPlayingCommand.Flags().StringP("url", "u", "", "The url for the audio file to be played")
	return nowPlayingCommand
}
