package table

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func manyRows(n int) []table.Row {
	rows := make([]table.Row, n)
	for i := range rows {
		rows[i] = table.Row{fmt.Sprintf("web-%02d", i), fmt.Sprintf("i-%017d", i), "running", "t3.medium", launched}
	}
	return rows
}

func mouse(m Model, button tea.MouseButton, action tea.MouseAction, y int) Model {
	updated, _ := m.Update(tea.MouseMsg{X: 5, Y: y, Button: button, Action: action})
	return updated.(Model)
}

func click(m Model, y int) Model {
	return mouse(m, tea.MouseButtonLeft, tea.MouseActionPress, y)
}

// lineOf returns the screen line showing the instance ID, or -1.
func lineOf(m Model, id string) int {
	for y, line := range strings.Split(m.View(), "\n") {
		if strings.Contains(line, id) {
			return y
		}
	}
	return -1
}

func TestClickHighlightsRow(t *testing.T) {
	m := newModel(testRows())
	m = click(m, lineOf(m, stageID))
	if got := m.table.SelectedRow()[colInstanceID]; got != stageID {
		t.Errorf("expected %s to be highlighted, got %s", stageID, got)
	}
	if m.done {
		t.Error("expected a click not to connect")
	}
}

func TestClickOutsideRowsKeepsHighlight(t *testing.T) {
	m := newModel(testRows())
	m = click(m, lineOf(m, stageID))
	for _, y := range []int{-1, 0, 1, 2, 10, 16, 17, 500} {
		if got := click(m, y).table.Cursor(); got != 1 {
			t.Errorf("click on line %d moved the highlight to %d", y, got)
		}
	}
}

func TestOnlyLeftPressHighlights(t *testing.T) {
	m := newModel(testRows())
	y := lineOf(m, stageID)
	if got := mouse(m, tea.MouseButtonRight, tea.MouseActionPress, y).table.Cursor(); got != 0 {
		t.Error("right click moved the highlight")
	}
	if got := mouse(m, tea.MouseButtonLeft, tea.MouseActionMotion, y).table.Cursor(); got != 0 {
		t.Error("drag moved the highlight")
	}
}

func TestWheelMovesHighlight(t *testing.T) {
	m := newModel(manyRows(40))
	for range 25 {
		m = mouse(m, tea.MouseButtonWheelDown, tea.MouseActionPress, 5)
	}
	if got := m.table.Cursor(); got != 25 {
		t.Fatalf("expected row 25 after scrolling down, got %d", got)
	}
	if lineOf(m, m.table.SelectedRow()[colInstanceID]) == -1 {
		t.Error("highlighted row is not visible after scrolling")
	}
	m = mouse(m, tea.MouseButtonWheelUp, tea.MouseActionPress, 5)
	if got := m.table.Cursor(); got != 24 {
		t.Errorf("expected row 24 after scrolling up, got %d", got)
	}
}

func TestClickInScrolledListKeepsRowUnderPointer(t *testing.T) {
	rows := manyRows(40)
	for scroll := range rows {
		for _, up := range []int{0, 5} {
			m := newModel(rows)
			for range scroll {
				m = mouse(m, tea.MouseButtonWheelDown, tea.MouseActionPress, 5)
			}
			for range up {
				m = mouse(m, tea.MouseButtonWheelUp, tea.MouseActionPress, 5)
			}
			for _, row := range rows {
				id := row[colInstanceID]
				y := lineOf(m, id)
				if y == -1 {
					continue
				}
				clicked := click(m, y)
				if got := clicked.table.SelectedRow()[colInstanceID]; got != id {
					t.Errorf("scroll %d up %d: clicked %s, highlighted %s", scroll, up, id, got)
				}
				if got := lineOf(clicked, id); got != y {
					t.Errorf("scroll %d up %d: %s moved from line %d to %d", scroll, up, id, y, got)
				}
			}
		}
	}
}

func TestTableFitsShortTerminal(t *testing.T) {
	for _, height := range []int{8, 12, 18, 40} {
		updated, _ := newModel(manyRows(40)).Update(tea.WindowSizeMsg{Width: 120, Height: height})
		if got := lipgloss.Height(updated.View()); got > height {
			t.Errorf("terminal height %d: table is %d high", height, got)
		}
	}
}

func TestShrinkingTerminalKeepsHighlightVisible(t *testing.T) {
	for scroll := range 40 {
		m := newModel(manyRows(40))
		for range scroll {
			m = mouse(m, tea.MouseButtonWheelDown, tea.MouseActionPress, 5)
		}
		for _, height := range []int{12, 8, 40} {
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: height})
			m = updated.(Model)
			if lineOf(m, m.table.SelectedRow()[colInstanceID]) == -1 {
				t.Errorf("row %d not visible at terminal height %d", scroll, height)
			}
		}
	}
}

func TestMouseAndResizeWithNoInstances(t *testing.T) {
	m := mouse(newModel(nil), tea.MouseButtonWheelDown, tea.MouseActionPress, 5)
	m = click(m, 3)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 8})
	if got := updated.(Model).selectedID; got != "" {
		t.Errorf("expected nothing selected, got %q", got)
	}
}
