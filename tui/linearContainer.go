package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	HORIZONTAL int = iota
	VERTICAL
	STACK
)

type ChildComponent struct {
	Model tea.Model
	/*
		The `behavior` field marks each component as having one of the following
		resizing behaviors (they get laid out in this order):
		  1. FIXED - The width/height of these components will always be set to the specified value
		  2. EXPAND - The components will try to fill all remaining space, but can shrink if there's not enough
	*/
	Behavior      int
	TargetWidth   int
	MinimumWidth  int
	TargetHeight  int
	MinimumHeight int
}

type LinearContainerModel struct {
	focusIndex      int
	ChildComponents []ChildComponent
	direction       int
}

func (m LinearContainerModel) Init() tea.Cmd {
	return nil
}

func (m *LinearContainerModel) SetFocusIndex(focusIndex int) int {
	length := len(m.ChildComponents)
	newIdx := (focusIndex%length + length) % length
	m.focusIndex = newIdx
	return newIdx
}

func (m *LinearContainerModel) SetDirection(direction int) *LinearContainerModel {
	m.direction = direction
	return m
}

func (m *LinearContainerModel) IsVertical() bool {
	return m.direction == VERTICAL
}

func (m *LinearContainerModel) IsHorizontal() bool {
	return m.direction == HORIZONTAL
}

func (m *LinearContainerModel) ResizeChildComponents(msg tea.WindowSizeMsg) tea.Cmd {
	var cmds []tea.Cmd
	numberOfFixedSizeComponents := 0
	sizeOfFixedSizeComponents := 0
	// 1.) Size the fixed-size components
	for i := 0; i < len(m.ChildComponents); i++ {
		if m.ChildComponents[i].Behavior == FIXED {
			// 1.1) Calculate the new size values to send to the component's Update function
			newMsg := msg
			if m.direction == HORIZONTAL {
				newMsg.Height = min(msg.Height, m.ChildComponents[i].TargetHeight)
				// size the component to it's desired fixed width
				newMsg.Width = m.ChildComponents[i].TargetWidth
				sizeOfFixedSizeComponents += newMsg.Width
			} else if m.direction == VERTICAL {
				newMsg.Width = min(msg.Width, m.ChildComponents[i].TargetWidth)
				// size the component to it's desired fixed height
				newMsg.Height = m.ChildComponents[i].TargetHeight
				sizeOfFixedSizeComponents += newMsg.Height
			}
			numberOfFixedSizeComponents++
			// 1.2) Send the new dimensions to the component's update function
			model, cmd := m.ChildComponents[i].Model.Update(newMsg)
			m.ChildComponents[i].Model = model
			cmds = append(cmds, cmd)
		}
	}
	// 2.) Evenly divide the remaining space among the remaining elements
	var size int
	if m.direction == HORIZONTAL {
		size = msg.Width
	} else if m.direction == VERTICAL {
		size = msg.Height
	}
	numberOfFlexibleComponents := len(m.ChildComponents) - numberOfFixedSizeComponents
	if numberOfFlexibleComponents < 1 {
		return tea.Batch(cmds...)
	}
	evenRemainingPortion := (size - sizeOfFixedSizeComponents) / numberOfFlexibleComponents
	for i := 0; i < len(m.ChildComponents); i++ {
		if m.ChildComponents[i].Behavior != FIXED {
			// 2.1) Calculate the new size values to send to the component's Update function
			newMsg := msg
			if m.direction == HORIZONTAL {
				newMsg.Height = min(msg.Height, m.ChildComponents[i].TargetHeight)
				// size the component to it's portion of the remaining width
				newMsg.Width = evenRemainingPortion
			} else if m.direction == VERTICAL {
				newMsg.Width = min(msg.Width, m.ChildComponents[i].TargetWidth)
				// size the component to it's portion of the remaining height
				newMsg.Height = evenRemainingPortion
			}
			// 2.2) Send the new dimensions to the component's update function
			model, cmd := m.ChildComponents[i].Model.Update(newMsg)
			m.ChildComponents[i].Model = model
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

/*
*

	This function visually stacks TUI elements, allowing the
	element on the bottom to show through the whitespace surrounding
	the element on the top. For example:
	XX
	XX
	stacked on top of
	####
	####
	####
	####
	would yield
	####
	#XX#
	#XX#
	####
	This returns an error if the top element is larger than the
	bottom element
*/
func StackStrings(bottom string, top string) (string, error) {
	topLines := strings.Split(top, "\n")
	topWidth := len(slices.MaxFunc(topLines, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}))
	bottomLines := strings.Split(bottom, "\n")
	bottomWidth := len(slices.MaxFunc(bottomLines, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}))
	if topWidth > bottomWidth || len(topLines) > len(bottomLines) {
		return "", fmt.Errorf("failed to stack components because the top is larger than the bottom")
	}
	horizontalPadding := int((bottomWidth - topWidth) / 2)
	verticalPadding := int((len(bottomLines) - len(topLines)) / 2)
	var output []string

	for i, line := range bottomLines {
		// if this line contains more than whitespace in the top overlay
		if i >= verticalPadding && i < verticalPadding+len(topLines) {
			topLine := topLines[i-verticalPadding]
			mergedLine := line[:horizontalPadding] + // the part of the bottom element with whitespace in front of it
				topLine + // the line of the top element that gets stacked on top
				line[horizontalPadding+len(topLine):] // the other part of the bottom element with whitespace in front of it
			output = append(output, mergedLine)
		} else {
			output = append(output, line)
		}
	}
	return strings.Join(output, "\n"), nil
}

func (m LinearContainerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, (&m).ResizeChildComponents(msg)
	case tea.KeyMsg:
		// if slices.Contains([]string{"q", "esc", "ctrl+c"}, msg.String()) {
		// 	if m.cancel != nil {
		// 		m.cancel()
		// 	}
		// 	return m, tea.Quit
		// }
		// return m, nil
	}
	for i := 0; i < len(m.ChildComponents); i++ {
		model, cmd := m.ChildComponents[i].Model.Update(msg)
		m.ChildComponents[i].Model = model
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)

}

func (m LinearContainerModel) View() (s string) {
	var views []string
	for i := 0; i < len(m.ChildComponents); i++ {
		views = append(views, m.ChildComponents[i].Model.View())
	}
	if m.direction == HORIZONTAL {
		return lipgloss.JoinHorizontal(
			lipgloss.Top,
			views...,
		)
	} else if m.direction == VERTICAL {
		return lipgloss.JoinVertical(
			lipgloss.Top,
			views...,
		)
	} else {
		stacked, err := StackStrings(
			views[0],
			"####\n#  #\n#  #\n####",
		)
		if err != nil {
			panic(err)
		}
		return stacked
	}
}
