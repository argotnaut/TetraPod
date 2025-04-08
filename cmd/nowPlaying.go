package cmd

import (
	"bytes"
	_ "image/png"
	"io"
	"log"
	"time"

	"github.com/spf13/cobra"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	raudio "github.com/hajimehoshi/ebiten/v2/examples/resources/audio"
)

type audioFileType int

const (
	wavFile audioFileType = iota
	mp3File
)

type Player struct {
	audioContext  *audio.Context
	audioPlayer   *audio.Player
	current       time.Duration
	total         time.Duration
	seBytes       []byte
	seCh          chan []byte
	volume128     int
	audioFileType audioFileType
}

func NewPlayer(audioContext *audio.Context, audioFileType audioFileType) (*Player, error) {
	type audioStream interface {
		io.ReadSeeker
		Length() int64
	}

	// bytesPerSample is the byte size for one sample (8 [bytes] = 2 [channels] * 4 [bytes] (32bit float)).
	// TODO: This should be defined in audio package.
	const bytesPerSample = 8
	var s audioStream

	switch audioFileType {
	case wavFile:
		var err error
		s, err = vorbis.DecodeF32(bytes.NewReader(raudio.Jab_wav))
		if err != nil {
			return nil, err
		}
	case mp3File:
		var err error
		s, err = mp3.DecodeF32(bytes.NewReader(raudio.Ragtime_mp3))
		if err != nil {
			return nil, err
		}
	default:
		panic("not reached")
	}
	p, err := audioContext.NewPlayerF32(s)
	if err != nil {
		return nil, err
	}
	const SAMPLE_RATE = 48000
	player := &Player{
		audioContext:  audioContext,
		audioPlayer:   p,
		total:         time.Second * time.Duration(s.Length()) / bytesPerSample / SAMPLE_RATE,
		volume128:     128,
		seCh:          make(chan []byte),
		audioFileType: audioFileType,
	}
	if player.total == 0 {
		player.total = 1
	}

	player.audioPlayer.Play()
	go func() {
		s, err := wav.DecodeF32(bytes.NewReader(raudio.Jab_wav))
		if err != nil {
			log.Fatal(err)
			return
		}
		b, err := io.ReadAll(s)
		if err != nil {
			log.Fatal(err)
			return
		}
		player.seCh <- b
	}()
	return player, nil
}

func (p *Player) Close() error {
	return p.audioPlayer.Close()
}

func (p *Player) playSEIfNeeded() {
	sePlayer := p.audioContext.NewPlayerF32FromBytes(p.seBytes)
	sePlayer.Play()
}

func (p *Player) update() error {
	select {
	case p.seBytes = <-p.seCh:
		close(p.seCh)
		p.seCh = nil
	default:
	}

	if p.audioPlayer.IsPlaying() {
		p.current = p.audioPlayer.Position()
	}
	// if err := p.seekBarIfNeeded(); err != nil {
	// 	return err
	// }
	// p.switchPlayStateIfNeeded()
	// p.playSEIfNeeded()
	// p.updateVolumeIfNeeded()

	// if inpututil.IsKeyJustPressed(ebiten.KeyU) {
	// 	b := ebiten.IsRunnableOnUnfocused()
	// 	ebiten.SetRunnableOnUnfocused(!b)
	// }
	return nil
}

func InitNowPlayingCommand() *cobra.Command {
	nowPlayingCommand := &cobra.Command{
		Use:     "nowplaying",
		Short:   "Show the podcast episode that is currently being played",
		Long:    "Show the podcast episode that is currently being played",
		Aliases: []string{"nowPlaying", "now-playing", "now"},
		Run: func(cmd *cobra.Command, args []string) {
			player, err := NewPlayer(audio.NewContext(48000), mp3File)
			if err != nil {
				log.Fatalf("Error creating the audio player: %+v", err)
			}
			for {
				time.Sleep(time.Second / 6)
				player.update()
			}
			// ebiten.RunGame()
		},
	}

	return nowPlayingCommand
}
