package tui

import (
	"fmt"
	"log"
	"pod/pod/core"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kevm/bubbleo/navstack"
	"github.com/mmcdole/gofeed"
)

type NowPlayingViewModel struct {
	linearContainer LinearContainerModel
	feedImageURL    *string
	episodeInfo     gofeed.Item
}

func (m *NowPlayingViewModel) GetImageURL() (string, error) {
	if m.episodeInfo.Image != nil && m.episodeInfo.Image.URL != "" {
		return m.episodeInfo.Image.URL, nil
	}
	if m.episodeInfo.ITunesExt != nil && m.episodeInfo.ITunesExt.Image != "" {
		return m.episodeInfo.ITunesExt.Image, nil
	}
	if m.feedImageURL != nil && *m.feedImageURL != "" {
		return *m.feedImageURL, nil
	}
	return "", fmt.Errorf("there was no image URL in episode info")
}

func (m *NowPlayingViewModel) GetAudioURL() (string, error) {
	// ASSUME: the enclosed file is actually an audio file
	if len(m.episodeInfo.Enclosures) > 0 {
		return m.episodeInfo.Enclosures[0].URL, nil
	}
	return "", fmt.Errorf("there was no audio file enclosed in the episode info")
}

func (m *NowPlayingViewModel) getDuration() string {
	return m.episodeInfo.ITunesExt.Duration
}

func (m *NowPlayingViewModel) GetNowPlayingViewModel(item gofeed.Item, imageURL *string) *NowPlayingViewModel {
	m.episodeInfo = item
	m.feedImageURL = imageURL
	imgURL, err := m.GetImageURL()
	if err != nil {
		log.Fatalln(err)
	}
	episodeInfoRightPannelModel := TabsModel{}.GetTabs([]TabChild{
		{
			tabName: "Description",
			childComponent: ChildComponent{
				Model: PagerModel{
					content: core.HTML2Text(m.episodeInfo.Description),
				},
				MaximumWidth:  1000,
				MaximumHeight: 1000,
				MinimumWidth:  40,
				MinimumHeight: 10,
			},
		},
		{
			tabName: "Publication",
			childComponent: ChildComponent{
				Model: PagerModel{
					content: core.HTML2Text(m.episodeInfo.Published),
				},
				MaximumWidth:  1000,
				MaximumHeight: 1000,
				MinimumWidth:  40,
				MinimumHeight: 10,
			},
		},
		{
			tabName: "Chapters",
			childComponent: ChildComponent{
				Model: PagerModel{
					content: core.HTML2Text("chapters . . ."),
				},
				MaximumWidth:  1000,
				MaximumHeight: 1000,
				MinimumWidth:  40,
				MinimumHeight: 10,
			},
		},
		{
			tabName: "Transcript",
			childComponent: ChildComponent{
				Model: PagerModel{
					content: core.HTML2Text("transcript . . ."),
				},
				MaximumWidth:  1000,
				MaximumHeight: 1000,
				MinimumWidth:  40,
				MinimumHeight: 10,
			},
		},
	})

	imageView := GetImageViewModel(imgURL, nil)
	episodeInfoViewModel := LinearContainerModel{}
	episodeInfoViewModel.SetDirection(HORIZONTAL)

	episodeInfoViewModel.ChildComponents = append(
		m.linearContainer.ChildComponents,
		ChildComponent{
			Model:         imageView,
			MaximumWidth:  imageView.currentDimensions.width,
			MaximumHeight: imageView.currentDimensions.height,
			MinimumWidth:  20,
			MinimumHeight: 10,
		},
		ChildComponent{
			Model:         episodeInfoRightPannelModel,
			MaximumWidth:  1000,
			MaximumHeight: imageView.currentDimensions.height,
			MinimumWidth:  40,
			MinimumHeight: 10,
		},
	)

	var duration time.Duration
	if m.episodeInfo.ITunesExt != nil && m.episodeInfo.ITunesExt.Duration != "" {
		durationString := core.Reverse(m.episodeInfo.ITunesExt.Duration)
		durationString = "s" + durationString
		durationString = strings.Replace(durationString, ":", "m", 1)
		durationString = strings.Replace(durationString, ":", "h", 1)
		duration, err = time.ParseDuration(core.Reverse(durationString))
		if err != nil {
			duration = 0
		}
	}

	newSeekBar := SeekBarModel{}.GetSeekBar(duration).WithPadding(2)

	m.linearContainer = LinearContainerModel{}
	m.linearContainer.SetDirection(VERTICAL)
	m.linearContainer.ChildComponents = append(m.linearContainer.ChildComponents,
		ChildComponent{
			Model:         episodeInfoViewModel,
			MaximumWidth:  1000,
			MaximumHeight: 1000,
			MinimumWidth:  20,
			MinimumHeight: 10,
		},
		// NOTE: placeholder for audio progress bar
		ChildComponent{
			Model:         newSeekBar,
			MaximumWidth:  1000,
			MaximumHeight: 3,
			MinimumWidth:  10,
			MinimumHeight: 3,
		},
	)

	terminalWidth, terminalHeight, err := core.GetTerminalSize()
	if err != nil {
		log.Fatalf("there was an issue trying to get the terminal size: %s\n", err.Error())
	}
	m.linearContainer.ResizeChildComponents(tea.WindowSizeMsg{
		Width:  terminalWidth,
		Height: terminalHeight,
	})
	return m
}

func (m NowPlayingViewModel) Init() tea.Cmd {
	return m.linearContainer.Init()
}

func (m NowPlayingViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			cmd := func() tea.Msg { return navstack.PopNavigation{} }
			// cmds = append(cmds, cmd)
			// rows, cols, err := core.GetTerminalSize()
			// if err == nil {
			// 	// If we can get the terminal size, send it to the view that's about
			// 	// to be revealed when this one gets popped off the stack. That way, if
			// 	// the terminal changed size while it was occluded, it can adjust
			// 	resizeCmd := func() tea.Msg {
			// 		return tea.WindowSizeMsg{
			// 			Width:  cols,
			// 			Height: rows,
			// 		}
			// 	}
			// 	cmds = append(cmds, resizeCmd)
			// }
			return m, cmd //tea.Sequence(cmds...)
		}
	}
	newLC, cmd := m.linearContainer.Update(msg)
	m.linearContainer = newLC.(LinearContainerModel)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m NowPlayingViewModel) View() string {
	return "\n" + m.linearContainer.View()
}
