package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type Command struct{ Usage, Description string }
type CommandGroup struct {
	Name     string
	Commands []Command
}

func (t *Theme) Help(version string, logo string, includeBanner bool) {
	if includeBanner {
		t.Banner(logo, version, "AS208753")
	}
	t.Header("6Project CLI", "Account and network controls from your terminal · https://6project.org")
	groups := []CommandGroup{
		{Name: "ACCOUNT", Commands: []Command{{"configure", "Set up username, API URL and token"}, {"auth login|status|logout", "Manage local API authentication"}, {"profile | account", "View account and service overview"}, {"actions", "List actions allowed for this account and token"}}},
		{Name: "NETWORK", Commands: []Command{{"status", "Show your assigned POP and personal service status"}}},
		{Name: "CONNECTIVITY", Commands: []Command{{"tunnel show|status", "Inspect your IPv6 tunnel"}, {"tunnel create --type TYPE --endpoint ADDRESS", "Create a supported tunnel"}, {"tunnel endpoint --value ADDRESS", "Change the remote tunnel endpoint"}, {"tunnel delete", "Delete the active tunnel"}, {"vpn show|status|link", "Inspect VPN access or retrieve its private link"}, {"vpn enable --method openvpn|wireguard", "Enable VPN access"}, {"vpn disable", "Disable VPN access"}}},
		{Name: "ROUTING", Commands: []Command{{"bgp show|status|routes", "Inspect your BGP state, session or routes"}, {"bgp enable|disable", "Change BGP service state"}, {"bgp route-mode none|default|full", "Set the supported route mode"}}},
		{Name: "DNS", Commands: []Command{{"rdns list", "List your reverse DNS records"}, {"rdns add --ip IPV6 --target HOSTNAME", "Queue a PTR record"}, {"rdns delete RECORD_ID", "Queue deletion of a PTR record"}, {"rdns nameservers show|set|delete", "Manage eligible pool-owned routed /48 delegation"}}},
		{Name: "DIAGNOSTICS", Commands: []Command{{"globalping create --target HOST --countries IT,DE", "Start a rate-limited public probe"}, {"globalping get MEASUREMENT_ID", "Read a measurement owned by this token"}}},
		{Name: "SYSTEM", Commands: []Command{{"update", "Install the latest checksum-verified release"}, {"version", "Print the installed version"}}},
	}
	for _, group := range groups {
		fmt.Fprintln(t.Out, "\n"+t.Section(group.Name))
		for _, command := range group.Commands {
			if t.Width < 100 {
				t.WriteWrapped("  ", t.Style("highlight", command.Usage), t.Width-2)
				t.WriteWrapped("    ", command.Description, t.Width-4)
				continue
			}
			usageWidth := min(42, max(22, t.Width/2))
			if lipgloss.Width(command.Usage)+lipgloss.Width(command.Description)+4 <= t.Width {
				fmt.Fprintf(t.Out, "  %-*s  %s\n", usageWidth, t.Style("highlight", command.Usage), command.Description)
			} else {
				fmt.Fprintf(t.Out, "  %s\n", t.Style("highlight", command.Usage))
				t.WriteWrapped("    ", command.Description, t.Width-4)
			}
		}
	}
	fmt.Fprintln(t.Out, "\n"+t.Section("Quick start"))
	fmt.Fprintln(t.Out, "  6project configure")
	fmt.Fprintln(t.Out, "  6project profile")
	fmt.Fprintln(t.Out, "  6project status")
	fmt.Fprintln(t.Out, "  6project tunnel status")
	fmt.Fprintln(t.Out, "\n"+t.Style("muted", "Global options:"))
	t.WriteWrapped("  ", "--json --yes --plain --no-color --no-banner", t.Width-2)
	t.WriteWrapped("  ", "Append --json to data commands for machine-readable output.", t.Width-2)
	t.WriteWrapped("\n", "Routed Prefix ordering and Bring Your Space remain dashboard-managed.", t.Width)
}
