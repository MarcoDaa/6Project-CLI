package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func fixtureStatus() StatusData {
	availability := 99.47
	coverage := 100.0
	return StatusData{
		Overall: "Operational", UpdatedAt: "2026-12-22T20:20:53Z", POP: "USA - Dallas, Texas", LookingGlass: "https://lg.6project.org",
		Services: []Service{{Name: "Dallas, Texas", Status: "OPERATIONAL", Availability: map[string]Metric{
			"7d":  {Availability: &availability, Checks: 1515, CoveragePct: &coverage},
			"30d": {Availability: &availability, Checks: 6080, CoveragePct: &coverage},
			"90d": {Availability: &availability, Checks: 18240, CoveragePct: &coverage},
		}}},
		Incidents:    []Incident{{Name: "Dallas IPv6 transport maintenance window", Status: "ONGOING", StartedAt: "2026-12-22 19:00 UTC"}, {Name: "Dallas transit packet loss investigation", Status: "INVESTIGATING"}},
		Maintenances: []Maintenance{{Name: "Dallas edge upgrade", Status: "scheduled", ScheduledStart: "2026-12-23 01:00 UTC", ScheduledEnd: "2026-12-23 02:00 UTC"}},
		Tunnel:       Personal{Status: "Checked on your assigned POP", Type: "GRE6", Endpoint: "2001:db8:ffff:ffff:ffff:ffff:ffff:ffff", Output: "interface is up\ntoken=do-not-leak"},
		BGP:          Personal{Status: "Not enabled for this account", ASN: "AS65000"},
		VPN:          Personal{Status: "Enabled", Method: "WireGuard"},
		RDNS:         Personal{Status: "Configured", Detail: "2 PTR records"},
	}
}

func TestStatusGolden80Columns(t *testing.T) {
	var out bytes.Buffer
	availability, coverage := 99.47, 100.0
	theme := New(&out, Options{Interactive: true, Color: false, Unicode: true, Width: 80})
	theme.RenderStatus(StatusData{Overall: "Operational", UpdatedAt: "2026-12-22T20:20:53Z", POP: "USA - Dallas, Texas", LookingGlass: "https://lg.6project.org", Services: []Service{{Name: "Dallas, Texas", Status: "OPERATIONAL", Availability: map[string]Metric{"7d": {Availability: &availability, Checks: 1515, CoveragePct: &coverage}}}}, Tunnel: Personal{Status: "Configured", Type: "GRE6"}, BGP: Personal{Status: "Not enabled for this account", ASN: "AS65000"}, VPN: Personal{Status: "Enabled", Method: "WireGuard"}, RDNS: Personal{Status: "No PTR records"}})
	want, err := os.ReadFile(filepath.Join("testdata", "status-80.golden"))
	if err != nil {
		t.Fatal(err)
	}
	normalizeLines := func(value string) string {
		return strings.TrimRight(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	}
	if normalizeLines(out.String()) != normalizeLines(string(want)) {
		t.Fatalf("status output changed from golden\n--- got ---\n%s\n--- want ---\n%s", out.String(), want)
	}
}

func TestOperationalStatesAndMissingMetricsRenderWithoutInventingValues(t *testing.T) {
	for _, state := range []string{"Operational", "Degraded", "Outage", "Maintenance"} {
		var out bytes.Buffer
		theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: 60})
		theme.RenderStatus(StatusData{Overall: state, Tunnel: Personal{Status: "Not configured"}, BGP: Personal{Status: "Enabled", ASN: "AS65000"}, VPN: Personal{Status: "Not enabled for this account"}})
		if !strings.Contains(out.String(), strings.ToUpper(state)) {
			t.Errorf("status %q missing from output", state)
		}
		if strings.Contains(out.String(), "Availability") || strings.Contains(out.String(), "%") {
			t.Errorf("status %q invented metrics for an empty dataset", state)
		}
		if !strings.Contains(out.String(), "Not configured") || !strings.Contains(out.String(), "Not enabled for this account") {
			t.Errorf("status %q lost disabled/unconfigured service state", state)
		}
	}
}

func TestASCIIAndNoColorHaveNoANSISequences(t *testing.T) {
	var out bytes.Buffer
	theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: 80})
	theme.Banner("6PROJECT", "v0.1.0", "AS208753")
	theme.RenderStatus(StatusData{Overall: "Operational", LookingGlass: "https://lg.6project.org"})
	if strings.Contains(out.String(), "\x1b") {
		t.Fatal("no-color terminal output contains ANSI escapes")
	}
	for _, unicodeGlyph := range []string{"●", "─", "↗", "█"} {
		if strings.Contains(out.String(), unicodeGlyph) {
			t.Errorf("ASCII fallback contains %q", unicodeGlyph)
		}
	}
	if !strings.Contains(out.String(), "Network AS AS208753") || !strings.Contains(out.String(), "*") {
		t.Fatal("ASCII branding or network ASN missing")
	}
}

func TestStatusResponsiveWidthsAndSensitiveValues(t *testing.T) {
	for _, width := range []int{40, 60, 80, 100, 120, 160} {
		var out bytes.Buffer
		theme := New(&out, Options{Interactive: true, Color: false, Unicode: true, Width: width})
		theme.RenderStatus(fixtureStatus())
		for i, line := range strings.Split(out.String(), "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("width %d line %d is %d columns: %q", width, i+1, got, line)
			}
		}
		if strings.Contains(out.String(), "token=do-not-leak") {
			t.Errorf("width %d leaked token-shaped diagnostic", width)
		}
		for _, want := range []string{"NETWORK HEALTH", "SERVICES", "INCIDENTS", "MAINTENANCE", "YOUR CONNECTIVITY", "Your ASN: AS65000", "WireGuard", "2 PTR records", "6project vpn link"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("width %d missing %q", width, want)
			}
		}
		if strings.Contains(out.String(), "do-not-leak") {
			t.Errorf("width %d failed to redact diagnostic secret", width)
		}
	}
}

func TestStatusMarkDoesNotMisclassifyDisabled(t *testing.T) {
	theme := New(&bytes.Buffer{}, Options{Interactive: true, Unicode: false})
	for _, state := range []string{"Not enabled for this account", "Not configured", "Disabled", "Not connected"} {
		mark, _ := theme.StatusMark(state)
		if mark != "-" {
			t.Errorf("%q got mark %q, want ASCII disabled mark", state, mark)
		}
	}
	mark, _ := theme.StatusMark("Enabled")
	if mark != "o" {
		t.Fatalf("enabled got mark %q", mark)
	}
}

func TestBannerPreservesLogoAndFallback(t *testing.T) {
	logo := "  6PROJECT\n /NETWORKS"
	var out bytes.Buffer
	theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: 120})
	theme.Banner(logo, "v1.2.3", "AS208753")
	got := out.String()
	if !strings.HasPrefix(got, logo+"\n") {
		t.Fatalf("logo leading geometry changed:\n%s", got)
	}
	if strings.Contains(got, "return `") || strings.Contains(got, "logo :=") {
		t.Fatalf("source text appeared in banner:\n%s", got)
	}
	if !strings.Contains(got, "v1.2.3") || !strings.Contains(got, "Network AS AS208753") {
		t.Fatalf("version/network identity missing:\n%s", got)
	}
}

func TestBannerResponsiveModes(t *testing.T) {
	logo := "ASCII LOGO MUST ONLY APPEAR IN LARGE MODE"
	for _, test := range []struct {
		width int
		want  string
		omit  string
	}{
		{width: 140, want: logo},
		{width: 80, want: "6PROJECT", omit: "NETWORKS"},
		{width: 40, want: "6PROJECT NETWORKS", omit: logo},
	} {
		var out bytes.Buffer
		theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: test.width})
		theme.Banner(logo, "v1.2.3", "AS208753")
		if !strings.Contains(out.String(), test.want) {
			t.Errorf("width %d banner missing %q:\n%s", test.width, test.want, out.String())
		}
		if test.omit != "" && strings.Contains(out.String(), test.omit) {
			t.Errorf("width %d banner unexpectedly contains %q:\n%s", test.width, test.omit, out.String())
		}
	}
}

func TestHelpResponsiveAndComplete(t *testing.T) {
	for _, width := range []int{40, 60, 80, 100, 120, 160} {
		var out bytes.Buffer
		theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: width})
		theme.Help("v0.1.0", "6PROJECT", false)
		for i, line := range strings.Split(out.String(), "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("width %d help line %d is %d columns", width, i+1, got)
			}
		}
		for _, want := range []string{"ACCOUNT", "NETWORK", "CONNECTIVITY", "ROUTING", "DNS", "DIAGNOSTICS", "SYSTEM", "rdns nameservers", "globalping create"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("width %d help missing %q", width, want)
			}
		}
	}
}

func TestSanitizeTextStripsControlsAndMasksCredentials(t *testing.T) {
	got := SanitizeText("\x1b[31mred\x1b[0m Authorization: Bearer abcdef token=secret password: hunter2\x00")
	for _, forbidden := range []string{"\x1b", "abcdef", "secret", "hunter2", "\x00"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("sanitized output contains %q: %q", forbidden, got)
		}
	}
	if !strings.Contains(got, "[REDACTED]") || !strings.Contains(got, "red") {
		t.Fatalf("unexpected sanitized output %q", got)
	}
}

func TestDarkBackgroundDetectionUsesTerminalHintOnly(t *testing.T) {
	if !darkBackgroundFromEnv("15;0") {
		t.Fatal("dark background hint was misclassified")
	}
	if darkBackgroundFromEnv("0;15") {
		t.Fatal("light background hint was misclassified")
	}
	if !darkBackgroundFromEnv("") {
		t.Fatal("unknown terminal background should use dark-safe default")
	}
}

func TestResponsiveTableFallsBackWithoutDroppingFields(t *testing.T) {
	var out bytes.Buffer
	theme := New(&out, Options{Interactive: true, Color: false, Unicode: false, Width: 80})
	value := map[string]any{"data": []any{map[string]any{"id": "1", "ip": "2001:db8::1", "target": "ptr.example.net", "status": "active", "detail": "long complete technical value"}}}
	theme.RenderResponse("RDNS", value)
	if !strings.Contains(out.String(), "detail") || !strings.Contains(out.String(), "long complete technical value") {
		t.Fatalf("responsive output dropped long table fields: %s", out.String())
	}
}
