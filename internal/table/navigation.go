package table

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// handleMouse highlights the clicked row and moves the highlight with the
// wheel. Mouse coordinates are only valid because the table is drawn from the
// top of the alternate screen.
func (m *Model) handleMouse(msg tea.MouseMsg) {
	if msg.Action != tea.MouseActionPress || !m.table.Focused() {
		return
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.table.MoveUp(1)
	case tea.MouseButtonWheelDown:
		m.table.MoveDown(1)
	case tea.MouseButtonLeft:
		if row := m.rowAt(msg.Y); row >= 0 {
			m.moveTo(row)
		}
	}
}

// rowAt returns the index of the row drawn on screen line y, or -1. The table
// does not expose its scroll position, so the row is found by instance ID.
func (m Model) rowAt(y int) int {
	lines := strings.Split(m.View(), "\n")
	if y < 0 || y >= len(lines) {
		return -1
	}
	for i, row := range m.rows {
		if strings.Contains(lines[y], row[colInstanceID]) {
			return i
		}
	}
	return -1
}

// moveTo moves the highlight one row at a time, because the table only keeps
// its scroll position correct for single steps.
func (m *Model) moveTo(row int) {
	if len(m.rows) == 0 {
		return
	}
	for m.table.Cursor() > row {
		m.table.MoveUp(1)
	}
	for m.table.Cursor() < row {
		m.table.MoveDown(1)
	}
}

// setHeight resizes the table. The table keeps its old scroll position when
// its height changes, so the highlight is moved back into view from the top.
func (m *Model) setHeight(height int) {
	before := m.table.Height()
	m.table.SetHeight(height)
	if m.table.Height() == before {
		return
	}
	cursor := m.table.Cursor()
	m.moveTo(0)
	m.moveTo(cursor)
}
