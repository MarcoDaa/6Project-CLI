package ui

import (
	"fmt"
	"net"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (t *Theme) RenderResponse(title string, value any) {
	t.Header(strings.ToUpper(title), "")
	t.renderValue("", value, 0)
}

func (t *Theme) renderValue(key string, value any, depth int) {
	prefix := strings.Repeat("  ", min(depth+1, 8))
	switch item := value.(type) {
	case map[string]any:
		if key != "" {
			fmt.Fprintln(t.Out, prefix+t.Style("secondary", strings.ToUpper(strings.ReplaceAll(key, "_", " "))))
		}
		keys := make([]string, 0, len(item))
		for child := range item {
			keys = append(keys, child)
		}
		sortStrings(keys)
		for _, child := range keys {
			t.renderValue(child, item[child], depth+1)
		}
	case []any:
		if len(item) == 0 {
			fmt.Fprintf(t.Out, "%s%s: no records\n", prefix, t.Style("muted", key))
			return
		}
		if rows, ok := objectRows(item); ok && t.Width >= 80 && t.tableFits(rows) {
			t.renderTable(key, rows, depth)
			return
		}
		fmt.Fprintf(t.Out, "%s%s (%d)\n", prefix, t.Style("secondary", key), len(item))
		for i, row := range item {
			fmt.Fprintf(t.Out, "%s%s %d\n", prefix, t.Glyph("├", "+"), i+1)
			t.renderValue("", row, depth+1)
		}
	case string:
		if item == "" {
			return
		}
		label := t.Style("muted", strings.ReplaceAll(key, "_", " "))
		semantic := t.semanticValue(key, item)
		if t.Width < 60 || lipgloss.Width(semantic)+lipgloss.Width(prefix)+22 > t.Width {
			fmt.Fprintf(t.Out, "%s%s\n", prefix, label)
			t.WriteWrapped(prefix+"  ", semantic, t.Width-lipgloss.Width(prefix)-2)
		} else {
			fmt.Fprintf(t.Out, "%s%s %s\n", prefix, padStyled(label, 20), semantic)
		}
	case nil:
		return
	default:
		fmt.Fprintf(t.Out, "%s%s %v\n", prefix, padStyled(t.Style("muted", strings.ReplaceAll(key, "_", " ")), 20), item)
	}
}

func (t *Theme) semanticValue(key, value string) string {
	k := strings.ToLower(key)
	if parsed := net.ParseIP(strings.TrimSpace(value)); parsed != nil {
		if parsed.To4() != nil {
			return t.Style("secondary", value)
		}
		return t.Style("ipv6", value)
	}
	switch {
	case strings.Contains(k, "prefix"), strings.Contains(k, "ipv6"):
		return t.Style("ipv6", value)
	case strings.Contains(k, "ipv4"):
		return t.Style("secondary", value)
	case k == "asn" || strings.HasSuffix(k, "_asn"):
		return t.Style("primary", value)
	case strings.Contains(k, "host"), strings.Contains(k, "domain"), strings.Contains(k, "target"):
		return t.Style("highlight", value)
	case strings.Contains(k, "status"), k == "state":
		_, styled := t.StatusMark(value)
		return styled
	default:
		return value
	}
}
