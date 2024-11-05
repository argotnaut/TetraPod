package tui

import (
	"cmp"
	"pod/pod/core"
	"slices"
	"strings"

	"sort"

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
		  1. FIXED - The width/height of these components will always be set to the value specified in `targetWidth`/`targetHeight`
		  2. BOUNDED - These components will try to keep the width/height specified in `targetWidth`/`targetHeight`,
		  			  but can be as small as specified by `minimumWidth`/`minimumHeight`
		  3. EXPAND - The components will try to fill all remaining space, but can shrink if there's not enough
	*/
	Behavior int
	/*
		Priority determines the order in which child components will get resized
	*/
	Priority      int
	TargetWidth   int
	MinimumWidth  int
	TargetHeight  int
	MinimumHeight int
}

func (m *ChildComponent) getTargetSize(lc LinearContainerModel) int {
	if lc.IsHorizontal() {
		return m.TargetWidth
	} else {
		return m.TargetHeight
	}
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

func (m *LinearContainerModel) setChildToTargetSize(childIdx int, msg tea.WindowSizeMsg, newSize int) tea.Cmd {
	var cmd tea.Cmd
	newMsg := msg
	if m.IsHorizontal() {
		newMsg.Height = min(msg.Height, m.ChildComponents[childIdx].TargetHeight)
		newMsg.Width = newSize
	} else {
		newMsg.Width = min(msg.Width, m.ChildComponents[childIdx].TargetWidth)
		newMsg.Height = newSize
	}
	model, cmd := m.ChildComponents[childIdx].Model.Update(newMsg)
	m.ChildComponents[childIdx].Model = model
	return cmd
}

func (m *LinearContainerModel) SizeFixedComponents(msg tea.WindowSizeMsg) ([]tea.Cmd, tea.WindowSizeMsg) {
	// Get all the fixed size child components
	fixedComponentIndices := []int{}
	for i := range m.ChildComponents {
		if m.ChildComponents[i].Behavior == FIXED {
			fixedComponentIndices = append(fixedComponentIndices, i)
		}
	}
	var cmds []tea.Cmd
	totalSizeMsg := tea.WindowSizeMsg{Height: 0, Width: 0}
	for _, idx := range fixedComponentIndices {
		// Calculate the new size values to send to the component's Update function
		newMsg := tea.WindowSizeMsg{
			Height: m.ChildComponents[idx].TargetHeight,
			Width:  m.ChildComponents[idx].TargetWidth,
		}
		// Update the total size of the fixed components in this container
		// (this is used to tell variable-sized components how much room is left for them)
		if m.IsHorizontal() {
			totalSizeMsg.Width += newMsg.Width
			// in this case, only the maximum childComponent height contributes to the container's height
			totalSizeMsg.Height = max(totalSizeMsg.Height, newMsg.Height)
		} else if m.IsVertical() {
			totalSizeMsg.Height += newMsg.Height
			// in this case, only the maximum childComponent width contributes to the container's width
			totalSizeMsg.Width = max(totalSizeMsg.Width, newMsg.Width)
		}
		// Send the new dimensions to the component's update function
		model, cmd := m.ChildComponents[idx].Model.Update(newMsg)
		m.ChildComponents[idx].Model = model
		cmds = append(cmds, cmd)
	}
	return cmds, totalSizeMsg
}

func (m *LinearContainerModel) ResizeChildComponents(msg tea.WindowSizeMsg) tea.Cmd {
	var cmds []tea.Cmd
	var sizeOfFixedSizeComponents tea.WindowSizeMsg
	cmds, sizeOfFixedSizeComponents = m.SizeFixedComponents(msg)
	// Evenly divide the remaining space among the variable-size components
	var remainingSize int
	if m.IsHorizontal() {
		remainingSize = msg.Width - sizeOfFixedSizeComponents.Width
	} else {
		remainingSize = msg.Height - sizeOfFixedSizeComponents.Height
	}
	// get the variable-size child components' indices
	variableIndices := []int{}
	for i := range m.ChildComponents {
		if m.ChildComponents[i].Behavior != FIXED {
			variableIndices = append(variableIndices, i)
		}
	}
	// sort the remaining child components' indices in order of ascending target size
	sort.Slice(variableIndices, func(a, b int) bool {
		return m.ChildComponents[variableIndices[a]].getTargetSize(*m) <
			m.ChildComponents[variableIndices[b]].getTargetSize(*m)
	})
	// iterate over the list of indices
	var remainingIndices []int
	var evenShareSize int
	for _, idx := range variableIndices {
		// get the size of an even share of the remaining space
		evenShareSize = int(remainingSize / len(m.ChildComponents[idx:]))
		// if this child component's is BOUNDED && its target size <= size of an even share
		targetSize := m.ChildComponents[idx].getTargetSize(*m)
		if m.ChildComponents[idx].Behavior == BOUNDED && targetSize <= evenShareSize {
			// set it's size to it's target size
			cmd := m.setChildToTargetSize(idx, msg, evenShareSize)
			cmds = append(cmds, cmd)
			// update the remaining size
			remainingSize = max(0, remainingSize-evenShareSize)
		} else {
			// add this index to the list of remaining child component indices to be resized
			remainingIndices = append(remainingIndices, idx)
		}
	}
	// iterate over the remaining child components' indices
	for _, idx := range remainingIndices {
		// set this child component's size to an even share of the remaining space
		cmd := m.setChildToTargetSize(idx, msg, evenShareSize)
		cmds = append(cmds, cmd)
	}

	return tea.Batch(cmds...)
}

/*
Pads every string in a slice of strings to the length of the longest string
*/
func fillLinesToBoundingBox(lines []string) []string {
	maxWidth := len(slices.MaxFunc(lines, func(a, b string) int {
		return cmp.Compare(core.RawLen(a), core.RawLen(b))
	}))
	var output []string
	for _, line := range lines {
		// Pad the line to the maximum line length
		output = append(output, line+strings.Repeat(" ", maxWidth-core.RawLen(line)))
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
	topWidth := core.RawLen(paddedTopLines[0])
	bottomWidth := core.RawLen(paddedBottomLines[0])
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
				charIdx >= (core.RawLen(paddedTopLines[0])+horizontalPaddingTop))
			isInBottomHorizontalPadding := (charIdx < horizontalPaddingBottom ||
				charIdx >= (core.RawLen(paddedBottomLines[0])+horizontalPaddingBottom))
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
			lipgloss.Bottom,
			views...,
		)
	} else if m.direction == VERTICAL {
		return lipgloss.JoinVertical(
			lipgloss.Bottom,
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
