package ui

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

func (t *Theme) Header(title, subtitle string) {
	fmt.Fprintln(t.Out, t.Style("highlight", title))
	if subtitle != "" {
		t.WriteWrapped("", t.Style("muted", subtitle), t.Width)
	}
}

func (t *Theme) KeyValue(key, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	labelWidth := 16
	if t.Width < 60 || lipgloss.Width(value) > max(20, t.Width-24) {
		fmt.Fprintf(t.Out, "  %s\n", t.Style("muted", key))
		t.WriteWrapped("    ", value, max(16, t.Width-6))
		return
	}
	if lipgloss.Width(key) > labelWidth {
		labelWidth = lipgloss.Width(key)
	}
	fmt.Fprintf(t.Out, "  %s  %s\n", t.Style("muted", key)+strings.Repeat(" ", max(0, labelWidth-lipgloss.Width(key))), value)
}

func (t *Theme) WriteWrapped(prefix, value string, width int) {
	if width < 12 {
		width = 12
	}
	words := strings.Fields(value)
	line := prefix
	for _, word := range words {
		if lipgloss.Width(word)+lipgloss.Width(prefix) > width {
			if line != prefix {
				fmt.Fprintln(t.Out, line)
				line = prefix
			}
			for lipgloss.Width(word) > width-lipgloss.Width(prefix) {
				runes := []rune(word)
				cut := len(runes)
				for cut > 1 && lipgloss.Width(string(runes[:cut])) > width-lipgloss.Width(prefix) {
					cut--
				}
				fmt.Fprintln(t.Out, prefix+string(runes[:cut]))
				word = string(runes[cut:])
			}
			line += word
			continue
		}
		if lipgloss.Width(line)+1+lipgloss.Width(word) > width && line != prefix {
			fmt.Fprintln(t.Out, line)
			line = prefix + word
			continue
		}
		if line != prefix {
			line += " "
		}
		line += word
	}
	if line != prefix {
		fmt.Fprintln(t.Out, line)
	}
}

func (t *Theme) StatusMark(status string) (string, string) {
	normalized := strings.ToLower(strings.TrimSpace(status))
	mark := t.Glyph("●", "*")
	kind := "muted"
	switch {
	case strings.Contains(normalized, "disabled"), strings.Contains(normalized, "not enabled"), strings.Contains(normalized, "not configured"), strings.Contains(normalized, "not connected"), strings.Contains(normalized, "no ptr records"), strings.Contains(normalized, "no records"), strings.Contains(normalized, "restored"), strings.Contains(normalized, "closed"):
		mark, kind = t.Glyph("○", "-"), "muted"
	case strings.Contains(normalized, "operational"), strings.Contains(normalized, "healthy"), strings.Contains(normalized, "connected"), normalized == "up", strings.Contains(normalized, "established"):
		kind = "success"
	case strings.Contains(normalized, "maintenance"):
		mark, kind = t.Glyph("▲", "!"), "warning"
	case strings.Contains(normalized, "degraded"), strings.Contains(normalized, "partial"), strings.Contains(normalized, "check unavailable"), strings.Contains(normalized, "unknown"):
		mark, kind = t.Glyph("▲", "!"), "warning"
	case strings.Contains(normalized, "outage"), strings.Contains(normalized, "disrupted"), strings.Contains(normalized, "down"), strings.Contains(normalized, "unavailable"), strings.Contains(normalized, "error"):
		mark, kind = t.Glyph("✗", "x"), "error"
	case strings.Contains(normalized, "enabled"), strings.Contains(normalized, "configured"), strings.Contains(normalized, "ongoing"):
		mark, kind = t.Glyph("◉", "o"), "secondary"
	}
	return t.Style(kind, mark), t.Style(kind, status)
}

func (t *Theme) Bar(percent float64, width int) string {
	if width < 1 {
		width = 1
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	const eighths = "▏▎▍▌▋▊▉█"
	if !t.Unicode {
		filled := int(float64(width)*percent/100 + 0.5)
		return t.Style("success", strings.Repeat("#", filled)) + t.Style("muted", strings.Repeat("-", width-filled))
	}
	units := int(float64(width*8)*percent/100 + 0.5)
	whole, remainder := units/8, units%8
	bar := strings.Repeat("█", whole)
	if remainder > 0 && whole < width {
		bar += string([]rune(eighths)[remainder-1])
	}
	remaining := width - lipgloss.Width(bar)
	if remaining > 0 {
		bar += strings.Repeat("░", remaining)
	}
	kind := "success"
	if percent < 99 {
		kind = "warning"
	}
	return t.Style(kind, bar)
}

func (t *Theme) GradientLogo(logo string) string {
	lines := strings.Split(logo, "\n")
	colors := []string{"#41E5B5", "#38BDF8", "#818CF8"}
	var out strings.Builder
	maxWidth := 0
	for _, line := range lines {
		if lipgloss.Width(line) > maxWidth {
			maxWidth = lipgloss.Width(line)
		}
	}
	for lineIndex, line := range lines {
		for col, r := range line {
			if !t.Color || r == ' ' {
				out.WriteRune(r)
				continue
			}
			position := 0.0
			if maxWidth > 1 {
				position = float64(col) / float64(maxWidth-1)
			}
			segmentPosition := position * float64(len(colors)-1)
			segment := min(len(colors)-2, int(segmentPosition))
			fraction := segmentPosition - float64(segment)
			out.WriteString(t.renderer.NewStyle().Foreground(lipgloss.Color(blendHex(colors[segment], colors[segment+1], fraction))).Bold(true).Render(string(r)))
		}
		if lineIndex < len(lines)-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func blendHex(left, right string, fraction float64) string {
	a, errA := hex.DecodeString(strings.TrimPrefix(left, "#"))
	b, errB := hex.DecodeString(strings.TrimPrefix(right, "#"))
	if errA != nil || errB != nil || len(a) != 3 || len(b) != 3 {
		return left
	}
	var blended [3]byte
	for i := range blended {
		blended[i] = byte(float64(a[i])*(1-fraction) + float64(b[i])*fraction)
	}
	return fmt.Sprintf("#%02X%02X%02X", blended[0], blended[1], blended[2])
}

func (t *Theme) Banner(logo, version, networkASN string) {
	if t.Width >= 120 {
		fmt.Fprintln(t.Out, t.GradientLogo(logo))
	} else if t.Width >= 80 {
		fmt.Fprintln(t.Out, t.Style("primary", "6PROJECT"))
	} else {
		fmt.Fprintln(t.Out, t.Style("primary", "6PROJECT NETWORKS"))
	}
	lineWidth := min(t.Width, 80)
	if lineWidth < 20 {
		lineWidth = 20
	}
	fmt.Fprintln(t.Out, t.Style("muted", strings.Repeat(t.Glyph("─", "-"), lineWidth)))
	detail := "6Project CLI " + version
	if networkASN != "" {
		detail += "  ·  Network AS " + networkASN
	}
	fmt.Fprintln(t.Out, t.Style("muted", detail))
	fmt.Fprintln(t.Out)
}

func (t *Theme) Truncate(value string, maxWidth int) string {
	if lipgloss.Width(value) <= maxWidth {
		return value
	}
	if maxWidth < 4 {
		runes := []rune(value)
		return string(runes[:min(maxWidth, utf8.RuneCountInString(value))])
	}
	runes := []rune(value)
	for len(runes) > 0 && lipgloss.Width(string(runes))+3 > maxWidth {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}
