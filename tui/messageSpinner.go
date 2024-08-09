package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	succes = spinner.Spinner{
		Frames: []string{"✔"},
		FPS:    time.Second / 10, //nolint:gomnd
	}
	failure = spinner.Spinner{
		Frames: []string{"✘"},
		FPS:    time.Second / 10, //nolint:gomnd
	}
	textStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Render
	spinnerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("69"))
)

const (
	SUCCESS_MESSAGE = "Success"
	FAILURE_MESSAGE = "Failure"
)

type StatusMessage struct {
	Message string
}

func GetSpinner(initialMessage string) *tea.Program {
	m := SpinnerModel{
		index: 0,
		statusMessages: []StatusMessage{
			{Message: initialMessage},
		},
		spinner: spinner.New(),
	}
	m.spinner.Style = spinnerStyle
	m.spinner.Spinner = spinner.Line

	return tea.NewProgram(m)
}

func GetSpinnerWithCancel(initialMessage string, cancel context.CancelFunc) *tea.Program {
	m := SpinnerModel{
		index: 0,
		statusMessages: []StatusMessage{
			{Message: initialMessage},
		},
		spinner: spinner.New(),
		cancel:  cancel,
	}
	m.spinner.Style = spinnerStyle
	m.spinner.Spinner = spinner.Line

	return tea.NewProgram(m)
}

func GetSpinnerModelWithCancel(initialMessage string, cancel context.CancelFunc) SpinnerModel {
	m := SpinnerModel{
		index: 0,
		statusMessages: []StatusMessage{
			{Message: initialMessage},
		},
		spinner: spinner.New(),
		cancel:  cancel,
	}
	m.spinner.Style = spinnerStyle
	m.spinner.Spinner = spinner.Line

	return m
}

type SpinnerModel struct {
	index          int
	statusMessages []StatusMessage
	spinner        spinner.Model
	cancel         context.CancelFunc
}

func (m SpinnerModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m SpinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if slices.Contains([]string{"q", "esc", "ctrl+c"}, msg.String()) {
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		}
		return m, nil
	case StatusMessage:
		m.statusMessages = append(m.statusMessages, msg)
		m.index++
		if strings.Contains(msg.Message, SUCCESS_MESSAGE) || strings.Contains(msg.Message, FAILURE_MESSAGE) || msg.Message == "" {
			return m.Finish(msg.Message)
		}
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	default:
		return m, nil
	}
}

func (m *SpinnerModel) SetCancelFunction(cancel context.CancelFunc) {
	m.cancel = cancel
}

func (m *SpinnerModel) Finish(message string) (tea.Model, tea.Cmd) {
	m.spinner = spinner.New()
	m.spinner.Style = spinnerStyle
	if strings.Contains(message, SUCCESS_MESSAGE) {
		m.spinner.Spinner = succes
	} else if strings.Contains(message, FAILURE_MESSAGE) {
		m.spinner.Spinner = failure
	}
	return m, tea.Quit
}

func (m SpinnerModel) View() (s string) {
	if m.statusMessages[m.index].Message == "" {
		return ""
	}
	s += fmt.Sprintf("\n %s %s\n\n", m.spinner.View(), textStyle(m.statusMessages[m.index].Message))
	return
}
