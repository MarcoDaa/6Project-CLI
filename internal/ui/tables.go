package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (t *Theme) renderTable(title string, rows []map[string]any, depth int) {
	keys := make([]string, 0)
	seen := map[string]bool{}
	for _, row := range rows {
		for key := range row {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	sortStrings(keys)
	if len(keys) == 0 {
		return
	}
	maxCols := min(4, (t.Width-4)/18)
	if maxCols < 1 || len(keys) > maxCols {
		for _, row := range rows {
			t.renderValue("", row, depth+1)
		}
		return
	}
	width := max(8, (t.Width-4)/len(keys)-2)
	prefix := strings.Repeat("  ", min(depth+1, 8))
	if title != "" {
		fmt.Fprintf(t.Out, "%s%s (%d)\n", prefix, t.Style("secondary", title), len(rows))
	}
	for _, key := range keys {
		fmt.Fprintf(t.Out, "%s ", padStyled(t.Style("muted", t.Truncate(key, width)), width))
	}
	fmt.Fprintln(t.Out)
	for _, row := range rows {
		for _, key := range keys {
			value := t.semanticValue(key, fmt.Sprint(row[key]))
			fmt.Fprintf(t.Out, "%s ", padStyled(value, width))
		}
		fmt.Fprintln(t.Out)
	}
}

func padStyled(value string, width int) string {
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}

func (t *Theme) tableFits(rows []map[string]any) bool {
	if len(rows) == 0 {
		return false
	}
	keys := map[string]bool{}
	for _, row := range rows {
		for key := range row {
			keys[key] = true
		}
	}
	if len(keys) == 0 || len(keys) > min(4, (t.Width-4)/18) {
		return false
	}
	width := max(8, (t.Width-4)/len(keys)-2)
	for key := range keys {
		if lipgloss.Width(key) > width {
			return false
		}
	}
	for _, row := range rows {
		for key, value := range row {
			if lipgloss.Width(t.semanticValue(key, fmt.Sprint(value))) > width {
				return false
			}
		}
	}
	return true
}
