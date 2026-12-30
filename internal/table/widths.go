package table

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

// Column positions, matching the cell order in BuildRows.
const (
	colName = iota
	colInstanceID
	colState
	colType
	colLaunched
)

const (
	cellPadding  = 2 // one space either side of every cell
	borderWidth  = 2 // left and right table borders
	minNameWidth = 16
)

var columnTitles = []string{"Name", "Instance ID", "State", "Type", "Launched"}

// Columns to drop when the terminal is too narrow, in order.
var hideOrder = []int{colLaunched, colType, colState}

// layout returns the columns and rows to display in a terminal of the given
// width. A width of 0 means the terminal size is not known yet.
func layout(rows []table.Row, terminalWidth int) ([]table.Column, []table.Row) {
	widths := contentWidths(rows)
	if terminalWidth > 0 {
		widths = fitWidths(widths, terminalWidth)
	}

	columns := make([]table.Column, len(columnTitles))
	for i, title := range columnTitles {
		columns[i] = table.Column{Title: title, Width: widths[i]}
	}

	display := make([]table.Row, len(rows))
	for i, row := range rows {
		display[i] = append(table.Row{}, row...)
		display[i][colName] = truncateMiddle(row[colName], widths[colName])
	}
	return columns, display
}

// contentWidths returns the width of the longest value or title in each column.
func contentWidths(rows []table.Row) []int {
	widths := make([]int, len(columnTitles))
	for i, title := range columnTitles {
		widths[i] = lipgloss.Width(title)
		for _, row := range rows {
			widths[i] = max(widths[i], lipgloss.Width(row[i]))
		}
	}
	return widths
}

// fitWidths narrows the columns to fit the terminal. Launched is hidden first,
// then Name is shortened, then Type and State are hidden. The table skips
// columns with a width of 0.
func fitWidths(content []int, terminalWidth int) []int {
	widths := append([]int{}, content...)
	excess := func() int { return tableWidth(widths) - terminalWidth }

	for _, col := range hideOrder {
		if excess() <= 0 {
			return widths
		}
		// Launched goes before Name is shortened at all; the others only go
		// once Name would drop below its minimum.
		if col != colLaunched && widths[colName]-excess() >= minNameWidth {
			break
		}
		widths[col] = 0
	}

	if over := excess(); over > 0 {
		widths[colName] = max(widths[colName]-over, 0)
	}
	return widths
}

// tableWidth returns the full rendered width, including padding and borders.
func tableWidth(widths []int) int {
	total := borderWidth
	for _, w := range widths {
		if w > 0 {
			total += w + cellPadding
		}
	}
	return total
}

// truncateMiddle shortens s to width, keeping twice as much of the end as the
// start because instance names end with the environment and role.
func truncateMiddle(s string, width int) string {
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 0 {
		return ""
	}

	runes := []rune(s)
	headWidth := (width - 1) / 3
	tailWidth := width - 1 - headWidth

	head := 0
	for used := 0; head < len(runes); head++ {
		used += lipgloss.Width(string(runes[head]))
		if used > headWidth {
			break
		}
	}
	tail := len(runes)
	for used := 0; tail > head; tail-- {
		used += lipgloss.Width(string(runes[tail-1]))
		if used > tailWidth {
			break
		}
	}
	return string(runes[:head]) + "…" + string(runes[tail:])
}
