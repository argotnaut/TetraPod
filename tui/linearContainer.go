package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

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
			} else if m.direction == STACK {
				newMsg.Width = min(msg.Width, m.ChildComponents[i].TargetWidth)
				newMsg.Height = min(msg.Height, m.ChildComponents[i].TargetHeight)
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
Pads every string in a slice of strings to the length of the longest string
*/
func fillLinesToBoundingBox(lines []string) []string {
	maxWidth := len(slices.MaxFunc(lines, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}))
	var output []string
	for _, line := range lines {
		clean := strings.Map(func(r rune) rune {
			if unicode.IsGraphic(r) {
				return r
			}
			return -1
		}, line)
		if len(clean) != len(line) {
			fmt.Println("Invisible!")
		}
		// Pad the line to the maximum line length
		output = append(output, line+strings.Repeat(" ", maxWidth-len(line)))
	}
	return output
}

/*
Replaces a character at a given position in a string
*/
func replaceCharAt(source string, index int, newChar string) string {
	if len(newChar) > 1 {
		return source
	}
	return source[:index] + newChar + source[index+1:]
}

/*
*

	This function visually stacks TUI elements, allowing the
	element on the bottom to show through the whitespace surrounding
	the element on the top in the resulting composite string. For example:
	 TOP    BOTTOM  COMPOSITE

	        #####   #####
	 XXX    #####   #XXX#
	 XXX  + ##### = #XXX#
	 XXX    #####   #XXX#
	        #####   #####

	         ###     ###
	XXXXX    ###    XXXXX
	XXXXX +  ###  = XXXXX
	XXXXX    ###    XXXXX
	         ###     ###
*/
func StackStrings(bottom string, top string) (string, error) {
	topLines := strings.Split(top, "\n")
	paddedTopLines := fillLinesToBoundingBox(topLines)
	bottomLines := strings.Split(bottom, "\n")
	paddedBottomLines := fillLinesToBoundingBox(bottomLines)
	if len(paddedTopLines) < 1 {
		return strings.Join(paddedBottomLines, "\n"), nil
	}
	if len(paddedBottomLines) < 1 {
		return strings.Join(paddedTopLines, "\n"), nil
	}
	topWidth := len(paddedTopLines[0])
	bottomWidth := len(paddedBottomLines[0])
	// Get the width and height of the composite string
	fullWidth := max(topWidth, bottomWidth)
	fullHeight := max(len(paddedTopLines), len(paddedBottomLines))
	// Get the vertical and horizontal padding that the top and bottom strings will need to reach that width/height
	horizontalPaddingTop := (fullWidth - topWidth) / 2
	verticalPaddingTop := (fullHeight - len(paddedTopLines)) / 2
	horizontalPaddingBottom := (fullWidth - bottomWidth) / 2
	verticalPaddingBottom := (fullHeight - len(paddedBottomLines)) / 2

	// composite will be the composite of the two stacked strings, with width=fullWidth and height=fullHeight
	composite := make([]string, fullHeight)
	// initialize composite as a 2D slice of whitespace strings
	for l := range len(composite) {
		composite[l] = strings.Repeat(" ", fullWidth)
	}

	for lineIdx, _ := range composite {
		isInTopVerticalPadding := (lineIdx < verticalPaddingTop || // lineIdx is in the padding before the top string starts
			lineIdx >= (len(paddedTopLines)+verticalPaddingTop)) // lineIdx is in the padding after the top string ends
		isInBottomVerticalPadding := (lineIdx < verticalPaddingBottom || // lineIdx is in the padding before the bottom string starts
			lineIdx >= (len(paddedBottomLines)+verticalPaddingBottom)) // lineIdx is in the padding after the bottom string ends
		for charIdx := range fullWidth {
			isInTopHorizontalPadding := (charIdx < horizontalPaddingTop ||
				charIdx >= (len(paddedTopLines[0])+horizontalPaddingTop))
			isInBottomHorizontalPadding := (charIdx < horizontalPaddingBottom ||
				charIdx >= (len(paddedBottomLines[0])+horizontalPaddingBottom))
			// if top string has a character here, use that one
			if !isInTopHorizontalPadding && !isInTopVerticalPadding {
				composite[lineIdx] = replaceCharAt(
					composite[lineIdx],
					charIdx,
					string(topLines[lineIdx-verticalPaddingTop][charIdx-horizontalPaddingTop]),
				)

				// else if bottom string has a character here, use that one
			} else if !isInBottomHorizontalPadding && !isInBottomVerticalPadding {
				composite[lineIdx] = replaceCharAt(
					composite[lineIdx],
					charIdx,
					string(bottomLines[lineIdx-verticalPaddingBottom][charIdx-horizontalPaddingBottom]),
				)
			}
			// else skip this location (it's already whitespace in composite)
		}
	}
	return strings.Join(composite, "\n"), nil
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
			views[1],
		)
		if err != nil {
			panic(err)
		}
		return stacked
	}
}
