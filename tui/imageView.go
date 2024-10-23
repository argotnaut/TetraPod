package tui

import (
	"pod/pod/core"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type ImageViewModel struct {
	imageURL          string
	scaleDivisor      *int
	fullScaleImage    string
	currentDimensions Dimensions
}

func GetImageViewModel(imageURL string, scaleDivisor *int) ImageViewModel {
	model := ImageViewModel{
		imageURL:     imageURL,
		scaleDivisor: scaleDivisor,
	}
	model.fullScaleImage = GetImage(model.imageURL, model.scaleDivisor)
	model.currentDimensions = model.GetFullScaleDimensions()
	return model
}

func (m ImageViewModel) GetFullScaleDimensions() Dimensions {
	imageLines := strings.Split(m.fullScaleImage, "\n")
	for i := range len(imageLines) {
		imageLines[i] = core.StripANSI(imageLines[i])
	}
	if len(imageLines) < 1 {
		return Dimensions{
			width:  0,
			height: 0,
		}
	} else {
		return Dimensions{
			width:  len([]rune(imageLines[0])),
			height: len(imageLines),
		}
	}
}

func (m ImageViewModel) Init() tea.Cmd {
	return nil
}

func (m ImageViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.currentDimensions = Dimensions{
			width:  min(m.currentDimensions.width, msg.Width),
			height: min(m.currentDimensions.height, msg.Height),
		}
	}
	return m, nil
}

func (m ImageViewModel) View() string {
	fullDimensions := m.GetFullScaleDimensions()
	if fullDimensions.height < 1 ||
		fullDimensions.width < 1 ||
		m.currentDimensions.height < 1 ||
		m.currentDimensions.width < 1 {
		return ""
	}
	if m.currentDimensions.width < fullDimensions.width { // || m.currentDimensions.height < fullDimensions.height
		smallestRatio := min(
			// NOTE: The order of divisor and dividend here is important because
			// GetImage() uses a scale divisor instead of a scale factor
			fullDimensions.width/m.currentDimensions.width,
			fullDimensions.height/m.currentDimensions.height,
		)
		// fmt.Printf("fullheight: %d\nfullwidth: %d\ncurrentheight: %d\ncurrentwidth: %d", fullDimensions.height, fullDimensions.width, m.currentDimensions.height, m.currentDimensions.width)
		return GetImage(m.imageURL, &smallestRatio)
	}
	return m.fullScaleImage
}
