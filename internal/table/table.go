package table

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

const (
	tableHeight    = 15
	minTableHeight = 3 // heading, divider and one row
	frameHeight    = 3 // top and bottom borders and the trailing newline
)

// model is the model for the table
type Model struct {
	table      table.Model
	rows       []table.Row
	selectedID string
	done       bool
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		columns, rows := layout(m.rows, msg.Width)
		m.table.SetColumns(columns)
		m.table.SetRows(rows)
		m.setHeight(max(min(tableHeight, msg.Height-frameHeight), minTableHeight))
	case tea.MouseMsg:
		m.handleMouse(msg)
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			if len(m.table.SelectedRow()) > 1 {
				m.selectedID = m.table.SelectedRow()[1]
				m.done = true
				return m, tea.Quit
			}
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.done {
		return ""
	}
	return baseStyle.Render(m.table.View()) + "\n"
}

// newModel builds the styled instance table
func newModel(rows []table.Row) Model {
	columns, displayRows := layout(rows, 0)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(displayRows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("33")).
		Bold(false)
	t.SetStyles(s)

	return Model{table: t, rows: rows}
}

// ShowTableAndSelect shows the table and selects the instance
func ShowTableAndSelect(rows []table.Row) string {
	finalModel, err := tea.NewProgram(newModel(rows), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	if err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

	// Cast the final model to get the selectedID
	if finalM, ok := finalModel.(Model); ok {
		return finalM.selectedID
	}
	
	return ""
}