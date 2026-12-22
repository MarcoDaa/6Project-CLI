package ui

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

type Options struct {
	Interactive bool
	Color       bool
	Unicode     bool
	Width       int
}

type Theme struct {
	Out         io.Writer
	Width       int
	Interactive bool
	Unicode     bool
	Color       bool
	Dark        bool
	renderer    *lipgloss.Renderer
}

const (
	primary   = "#41E5B5"
	secondary = "#38BDF8"
	success   = "#22C55E"
	warning   = "#F59E0B"
	error     = "#EF4444"
	ipv6      = "#C084FC"
	muted     = "#94A3B8"
	borders   = "#334155"
	text      = "#E2E8F0"
	highlight = "#67E8F9"
)

func New(out io.Writer, options Options) *Theme {
	if out == nil {
		out = io.Discard
	}
	width := options.Width
	if width < 1 {
		if f, ok := out.(*os.File); ok {
			if detected, _, err := term.GetSize(int(f.Fd())); err == nil && detected > 0 {
				width = detected
			}
		}
	}
	if width < 1 {
		width = 80
	}
	if width > 200 {
		width = 200
	}
	t := &Theme{Out: out, Width: width, Interactive: options.Interactive, Unicode: options.Unicode, Color: options.Color && options.Interactive}
	t.renderer = lipgloss.NewRenderer(out)
	t.Dark = darkBackgroundFromEnv(os.Getenv("COLORFGBG"))
	t.renderer.SetHasDarkBackground(t.Dark)
	if !t.Color {
		t.renderer.SetColorProfile(termenvAscii())
	}
	return t
}

func darkBackgroundFromEnv(value string) bool {
	if value == "" {
		return true
	}
	parts := strings.Split(value, ";")
	background, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil || background < 0 || background > 15 {
		return true
	}
	return background < 7
}

// termenvAscii is isolated so the rest of the UI does not depend on profile details.
func termenvAscii() termenv.Profile { return termenv.Ascii }

func (t *Theme) Enabled() bool { return t.Interactive }

func (t *Theme) color(hex string) lipgloss.TerminalColor {
	if !t.Color {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(hex)
}

func (t *Theme) Style(kind, value string) string {
	palette := map[string]string{
		"primary": primary, "secondary": secondary, "success": success,
		"warning": warning, "error": error, "ipv6": ipv6, "muted": muted,
		"highlight": highlight, "text": text,
	}
	fg := palette[kind]
	if fg == "" {
		fg = text
	}
	if !t.Dark {
		switch kind {
		case "primary":
			fg = "#087A5A"
		case "secondary":
			fg = "#0369A1"
		case "success":
			fg = "#15803D"
		case "warning":
			fg = "#B45309"
		case "error":
			fg = "#B91C1C"
		case "ipv6":
			fg = "#7E22CE"
		case "muted":
			fg = "#64748B"
		case "highlight":
			fg = "#0E7490"
		case "text":
			fg = "#1E293B"
		}
	}
	style := t.renderer.NewStyle().Foreground(t.color(fg))
	if kind == "primary" || kind == "success" || kind == "error" || kind == "highlight" {
		style = style.Bold(true)
	}
	return style.Render(value)
}

func (t *Theme) Glyph(unicode, ascii string) string {
	if t.Unicode {
		return unicode
	}
	return ascii
}

func (t *Theme) Section(title string) string {
	line := strings.Repeat(t.Glyph("─", "-"), max(3, t.Width-lipgloss.Width(title)-5))
	if t.Width < 48 {
		return t.Style("primary", strings.ToUpper(title))
	}
	return t.Style("primary", strings.ToUpper(title)) + " " + t.Style("muted", line)
}
