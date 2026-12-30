package table

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	liveName  = "gardeningexpress-livem2-magento-web"
	stageName = "gardeningexpress-stagem2-magento-db"
	liveID    = "i-0bca23a2fb2f18c51"
	stageID   = "i-0319146c8416c024c"
	launched  = "2026-07-10 14:11:12"
)

func testRows() []table.Row {
	return []table.Row{
		{liveName, liveID, "running", "c8i.2xlarge", launched},
		{stageName, stageID, "terminated", "m8i-flex.large", launched},
	}
}

func resize(t *testing.T, m Model, width int) Model {
	t.Helper()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 40})
	return updated.(Model)
}

func assertVisible(t *testing.T, view string, values ...string) {
	t.Helper()
	for _, v := range values {
		if !strings.Contains(view, v) {
			t.Errorf("expected %q to be visible in:\n%s", v, view)
		}
	}
}

func assertHidden(t *testing.T, view string, values ...string) {
	t.Helper()
	for _, v := range values {
		if strings.Contains(view, v) {
			t.Errorf("expected %q to be hidden in:\n%s", v, view)
		}
	}
}

func TestColumnsFitContentBeforeTerminalSizeIsKnown(t *testing.T) {
	view := newModel(testRows()).View()
	assertVisible(t, view, liveName, stageName, "m8i-flex.large", launched)
}

func TestColumnsAreNoWiderThanContent(t *testing.T) {
	rows := []table.Row{{"web", "i-123", "running", "t3.medium", launched}}
	// Content 4 (Name heading), 11 (Instance ID heading), 7, 9, 19,
	// plus 2 padding per column and 2 for the border.
	want := 4 + 11 + 7 + 9 + 19 + 5*2 + 2
	if got := lipgloss.Width(newModel(rows).View()); got != want {
		t.Errorf("expected width %d, got %d", want, got)
	}
}

func TestWideTerminalShowsEverything(t *testing.T) {
	view := resize(t, newModel(testRows()), 200).View()
	assertVisible(t, view, liveName, stageName, "m8i-flex.large", "Launched", launched)
}

func TestLaunchedIsHiddenBeforeNameIsShortened(t *testing.T) {
	view := resize(t, newModel(testRows()), 100).View()
	assertHidden(t, view, "Launched", launched)
	assertVisible(t, view, liveName, stageName, liveID, "terminated", "m8i-flex.large")
}

func TestNameIsShortenedInTheMiddle(t *testing.T) {
	view := resize(t, newModel(testRows()), 80).View()
	assertHidden(t, view, liveName, stageName)
	assertVisible(t, view, "…", "livem2-magento-web", "tagem2-magento-db", liveID, stageID, "terminated", "m8i-flex.large")
}

func TestVeryNarrowTerminalKeepsInstanceID(t *testing.T) {
	view := resize(t, newModel(testRows()), 40).View()
	assertVisible(t, view, liveID, stageID)
	assertHidden(t, view, "m8i-flex.large", "terminated", "Launched")
}

func TestTableNeverExceedsTerminalWidth(t *testing.T) {
	// 23 is the instance ID column on its own.
	for width := 23; width <= 130; width++ {
		if got := lipgloss.Width(resize(t, newModel(testRows()), width).View()); got > width {
			t.Errorf("terminal width %d: table is %d wide", width, got)
		}
	}
}

func TestGrowingTerminalRestoresFullContent(t *testing.T) {
	m := resize(t, newModel(testRows()), 40)
	view := resize(t, m, 200).View()
	assertVisible(t, view, liveName, "terminated", "m8i-flex.large", launched)
}

func TestResizeKeepsSelection(t *testing.T) {
	updated, _ := newModel(testRows()).Update(tea.KeyMsg{Type: tea.KeyDown})
	m := resize(t, updated.(Model), 40)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := updated.(Model).selectedID; got != stageID {
		t.Errorf("expected %s, got %q", stageID, got)
	}
}

func TestNoInstancesCanBeResized(t *testing.T) {
	assertVisible(t, resize(t, newModel(nil), 80).View(), "Name", "Instance ID")
}

func TestTruncateMiddle(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		width int
		want  string
	}{
		{"fits", "web", 3, "web"},
		{"keeps more of the end", "customer-live-web", 10, "cus…ve-web"},
		{"single column", "customer", 1, "…"},
		{"zero width", "customer", 0, ""},
		{"wide characters stay within width", "世界世界世界", 7, "世…世界"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := truncateMiddle(tt.in, tt.width); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
