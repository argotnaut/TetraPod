package tui

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const DEFAULT_TABLE_HEIGHT = 10

var tableStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render

type ColumnWidthRule int

const (
	FIXED int = iota
	BOUNDED
	FILL
)

type columnWidthInfo struct {
	initialColumnWidths []int
	fixedColumns        []int // the indices of columns whose width are fixed
	greedyColumns       []int // the indices of columns whose width should grow to the available space
}

type TableModel struct {
	table           table.Model
	columns         []table.Column
	columnWidthInfo columnWidthInfo
	options         TableOptions
}

// optional values to specify when creating a table
type TableOptions struct {
	height     int
	width      int
	helpString string
	hideHelp   bool
}

func (m TableModel) Init() tea.Cmd { return nil }

func (m *TableModel) Resize(width int, height int) {
	/**
		This function resizes each column according to whichever one of the
		three following styling categories it falls into:
		  1. Fixed - The width of these columns will always be set to the value specified in initialColumnWidths
		  2. Bounded - These columns will try to keep the width specified in initialColumnWidths, but can be smaller
		  3. Fill - The columns will try to fill as much space as possible, but can shrink if there's not enough
		None of these columns will ever be narrower than their header string's width (so we're accepting the
	    possibility that some columns will get cut off at very small window widths)
	*/
	// 1. Size the fixed-width columns
	widthOfFixedColumns := 0
	for i := 0; i < len(m.columnWidthInfo.fixedColumns); i++ {
		// Get the index of the fixed column
		targetIdx := m.columnWidthInfo.fixedColumns[i]
		// Set the given table column to be its desired fixed width
		newWidth := max(
			m.columnWidthInfo.initialColumnWidths[targetIdx],
			len(m.columns[targetIdx].Title),
		)
		widthOfFixedColumns += newWidth
		m.columns[targetIdx].Width = newWidth
	}

	// 2. Initialize all the other columns to their minimum widths
	minimumWidthOfUnfixedColumns := 0
	minimumWidthOfFillColumns := 0
	for i := 0; i < len(m.columns); i++ {
		if !slices.Contains(m.columnWidthInfo.fixedColumns, i) {
			// Set the given table column to be the width of its header string
			newWidth := len(m.columns[i].Title)
			minimumWidthOfUnfixedColumns += newWidth
			m.columns[i].Width = newWidth
			if !slices.Contains(m.columnWidthInfo.greedyColumns, i) {
				minimumWidthOfFillColumns += newWidth
			}
		}
	}

	// 3. Try to expand each normal column to its desired width (starting from the right)
	actualWidthOfUnfixedColumns := minimumWidthOfUnfixedColumns
	for i := len(m.columns) - 1; i >= 0; i-- {
		// Get the desired width for the given column
		newWidth := max(
			m.columnWidthInfo.initialColumnWidths[i],
			len(m.columns[i].Title),
		)
		amountGrown := newWidth - len(m.columns[i].Title)
		if !slices.Contains(m.columnWidthInfo.fixedColumns, i) &&
			!slices.Contains(m.columnWidthInfo.greedyColumns, i) &&
			(widthOfFixedColumns+actualWidthOfUnfixedColumns+amountGrown) < width {
			// Set the given table column to its desired width
			m.columns[i].Width = newWidth
			// Update the width of remaining columns to account for the amount this column grew
			actualWidthOfUnfixedColumns += amountGrown
		}
	}

	// 4. Try to expand the greedy columns as much as possible
	remainingWidth := width - (widthOfFixedColumns + actualWidthOfUnfixedColumns + (len(m.columns))) // any space not taken up by fixed or normal columns is now fair game
	for i := 0; i < len(m.columns); i++ {
		if slices.Contains(m.columnWidthInfo.greedyColumns, i) {
			// Set the given table column to an even portion of the remaining width
			m.columns[i].Width = max(
				remainingWidth/len(m.columnWidthInfo.greedyColumns), // the remaining width is split evenly among the greedy columns
				len(m.columns[i].Title),
			)
		}
	}

	m.table.SetWidth(width)
	m.table.SetHeight(min(height-6, DEFAULT_TABLE_HEIGHT))
}

func (m TableModel) InitTableModel(
	columns []table.Column,
	rows []table.Row,
	options *TableOptions,
	columnWidthRules []ColumnWidthRule,
) TableModel {
	// Record the initial column widths and sizing information
	for i := 0; i < len(columns); i++ {
		columns[i].Title = strings.ReplaceAll(columns[i].Title, " ", "_")
		if i < len(columnWidthRules) {
			switch columnWidthRules[i] {
			case ColumnWidthRule(FIXED):
				m.columnWidthInfo.fixedColumns = append(m.columnWidthInfo.fixedColumns, i)
			case ColumnWidthRule(FILL):
				m.columnWidthInfo.greedyColumns = append(m.columnWidthInfo.greedyColumns, i)
			}
		}
		m.columnWidthInfo.initialColumnWidths = append(m.columnWidthInfo.initialColumnWidths, columns[i].Width)
	}
	// create the table
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(DEFAULT_TABLE_HEIGHT),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)
	m.table = t
	m.columns = columns
	// apply any optional parameters
	if options != nil {
		m.options = *options
		// resize it
		if options.height > 0 && options.width > 0 {
			m.Resize(options.width, options.height)
		}
	}
	return m
}

func GetTable(columns []table.Column, rows []table.Row, options *TableOptions, columnWidthRules []ColumnWidthRule) *tea.Program {
	newTable := TableModel{}.InitTableModel(
		columns,
		rows,
		options,
		columnWidthRules,
	)
	return tea.NewProgram(newTable)
}

func (m TableModel) GetSelectedRowData() map[string]string {
	output := map[string]string{}
	row := m.table.SelectedRow()
	for i := 0; i < len(m.columns); i++ {
		output[m.columns[i].Title] = row[i]
	}
	return output
}

func (m TableModel) GetSelectedRowJSON() string {
	row := m.table.SelectedRow()
	value := make(map[string]string, len(row))
	for i := 0; i < len(row); i++ {
		value[m.columns[i].Title] = row[i]
	}
	output, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fmt.Println("error printing row data: ", err)
	}
	return string(output)
}

func PrintTableView(columns []table.Column, rows []table.Row) {
	m := TableModel{}.InitTableModel(columns, rows, nil, nil)
	fmt.Printf("%v\n", tableStyle.Render(m.table.View()))
}

func (m TableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Resize(msg.Width, msg.Height)
		m.table.UpdateViewport()
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m TableModel) helpView() string {
	if m.options.helpString != "" {
		return helpStyle("\n  " + m.options.helpString + "\n")
	}
	return helpStyle("\n  ↑/↓: Navigate • q/ctrl+c: Quit\n")
}

func (m TableModel) View() string {
	output := tableStyle.Render(m.table.View())
	if !m.options.hideHelp {
		output += m.helpView()
	}
	return output
}
