package tui

import (
	"sort"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	HORIZONTAL = true
	VERTICAL   = false
)

type ChildComponent struct {
	Model tea.Model
	/*
		The `behavior` field marks each component as having one of the following
		resizing behaviors (they get laid out in this order):
		  1. FIXED - The width/height of these components will always be set to the value specified in `targetWidth`/`targetHeight`
		  2. BOUNDED - These components will try to keep the width/height specified in `targetWidth`/`targetHeight`,
		  			  but can be as small as specified by `minimumWidth`/`minimumHeight`
		  3. FILL - The components will try to fill all remaining space, but can shrink if there's not enough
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
	direction       bool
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

func (m *LinearContainerModel) SetDirection(direction bool) *LinearContainerModel {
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
		evenShareSize = remainingSize / len(variableIndices[idx:])
		// if this child component's is BOUNDED && its target size <= size of an even share
		targetSize := m.ChildComponents[idx].getTargetSize(*m)
		if m.ChildComponents[idx].Behavior == BOUNDED && targetSize <= evenShareSize {
			// set it's size to it's target size
			cmd := m.setChildToTargetSize(idx, msg, evenShareSize)
			cmds = append(cmds, cmd)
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
	if m.direction {
		return lipgloss.JoinHorizontal(
			lipgloss.Top,
			views...,
		)
	} else {
		return lipgloss.JoinVertical(
			lipgloss.Top,
			views...,
		)
	}
}
