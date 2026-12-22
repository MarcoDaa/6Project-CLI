package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/MarcoDaa/6Project-CLI/internal/client"
	"github.com/MarcoDaa/6Project-CLI/internal/config"
	"github.com/MarcoDaa/6Project-CLI/internal/updater"
)

const defaultAPI = "https://api.6project.org/api/v1"
const defaultAPIHost = "https://api.6project.org"

var version = "dev"

func init() {
	version = resolveVersion(version, buildInfo())
}

func buildInfo() *debug.BuildInfo {
	info, _ := debug.ReadBuildInfo()
	return info
}

func resolveVersion(linked string, info *debug.BuildInfo) string {
	if linked != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return linked
	}
	return info.Main.Version
}

func main() {
	if err := execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, style("error", "\x1b[31m"), err)
		os.Exit(1)
	}
}

func execute(args []string) error {
	jsonOutput := false
	yes := false
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
		} else if arg == "--yes" {
			yes = true
		} else {
			filtered = append(filtered, arg)
		}
	}
	args = filtered
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		showUpdateNotice(jsonOutput)
		help()
		return nil
	}
	if args[0] == "--version" || args[0] == "version" {
		fmt.Println("6project " + version)
		return nil
	}
	if args[0] == "configure" {
		return configure()
	}
	if args[0] == "update" {
		return updater.Install(version)
	}
	showUpdateNotice(jsonOutput)
	if isTerminal() && !jsonOutput && os.Getenv("6PROJECT_NO_BANNER") == "" {
		banner()
	}
	if args[0] == "auth" {
		return auth(args[1:])
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	c, err := client.New(cfg.APIURL, cfg.Username, cfg.Token)
	if err != nil {
		return err
	}
	return command(c, args, jsonOutput, yes)
}

func showUpdateNotice(jsonOutput bool) {
	if jsonOutput || !isTerminal() {
		return
	}
	if latest, err := updater.Check(version); err == nil && latest != "" {
		fmt.Fprintf(os.Stderr, "Update available: %s (installed: %s). Run `6project update` to install it.\n", latest, version)
	}
}

func configure() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("configure requires an interactive terminal; use auth login --token-file or --token-stdin for scripted setup")
	}
	reader := bufio.NewReader(os.Stdin)
	read := func(label, fallback string) (string, error) {
		if fallback != "" {
			fmt.Printf("%s [%s]: ", label, fallback)
		} else {
			fmt.Printf("%s: ", label)
		}
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		value := strings.TrimSpace(line)
		if value == "" {
			value = fallback
		}
		return value, nil
	}
	username, err := read("Dashboard username", "")
	if err != nil || username == "" {
		if err != nil {
			return err
		}
		return errors.New("username is required")
	}
	apiHost, err := read("API URL", defaultAPIHost)
	if err != nil {
		return err
	}
	apiBase := strings.TrimRight(apiHost, "/")
	if !strings.HasSuffix(apiBase, "/api/v1") {
		apiBase += "/api/v1"
	}
	fmt.Print("API token (paste; input hidden): ")
	tokenBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return err
	}
	token := strings.TrimSpace(string(tokenBytes))
	for i := range tokenBytes {
		tokenBytes[i] = 0
	}
	if token == "" {
		return errors.New("API token is required")
	}
	c, err := client.New(apiBase, username, token)
	if err != nil {
		return err
	}
	checkpoint(1, 3, "API URL and username validated")
	data, _, err := c.Request("GET", "/me", nil)
	if err != nil {
		return fmt.Errorf("credential verification failed: %w", err)
	}
	var response struct {
		Data struct {
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &response); err != nil || !strings.EqualFold(response.Data.Username, username) {
		return errors.New("API returned an unexpected account identity")
	}
	checkpoint(2, 3, "Token and account identity verified by 6Project API")
	if err := config.Save(config.Config{Username: username, Token: token, APIURL: apiBase}); err != nil {
		return err
	}
	checkpoint(3, 3, "Configuration saved for the current OS user")
	fmt.Printf("Configuration verified and saved for %s. You can now run `6project profile`.\n", username)
	return nil
}

type statusAvailability struct {
	Availability    *float64 `json:"availability"`
	Checks          int      `json:"checks"`
	FailedChecks    int      `json:"failed_checks"`
	DowntimeSeconds int      `json:"downtime_seconds"`
	CoveragePct     *float64 `json:"coverage_pct"`
}

type statusService struct {
	Name         string                        `json:"name"`
	Status       string                        `json:"status"`
	Order        int                           `json:"order"`
	Availability map[string]statusAvailability `json:"availability,omitempty"`
}

type statusIncident struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	StartedAt string `json:"started_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type statusMaintenance struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	ScheduledStart string `json:"scheduled_start,omitempty"`
	ScheduledEnd   string `json:"scheduled_end,omitempty"`
}

type personalBGPStatus struct {
	Status string `json:"status"`
	ASN    string `json:"asn,omitempty"`
	Output string `json:"output,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type personalServiceStatus struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Output string `json:"output,omitempty"`
}

type personalTunnelStatus struct {
	personalServiceStatus
	Type     string `json:"type,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
}

type personalVPNStatus struct {
	personalServiceStatus
	Method      string `json:"method,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
}

type statusView struct {
	Overall        string               `json:"overall"`
	UpdatedAt      string               `json:"updated_at,omitempty"`
	Services       []statusService      `json:"services"`
	Incidents      []statusIncident     `json:"incidents"`
	Maintenances   []statusMaintenance  `json:"maintenances"`
	LookingGlass   string               `json:"looking_glass"`
	PersonalPOP    string               `json:"personal_pop,omitempty"`
	PersonalTunnel personalTunnelStatus `json:"personal_tunnel"`
	PersonalBGP    personalBGPStatus    `json:"personal_bgp"`
	PersonalVPN    personalVPNStatus    `json:"personal_vpn"`
}

func loadStatus(c *client.Client) (statusView, error) {
	var view statusView
	data, _, err := c.Request("GET", "/status", nil)
	if err != nil {
		return view, err
	}
	var response struct {
		Data struct {
			Overall struct {
				Status      string `json:"status"`
				Label       string `json:"label"`
				GeneratedAt string `json:"generated_at"`
			} `json:"overall"`
			Components   []statusService     `json:"components"`
			Incidents    []statusIncident    `json:"incidents"`
			Maintenances []statusMaintenance `json:"maintenances"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return view, errors.New("invalid network status response")
	}
	view.Overall = response.Data.Overall.Label
	if view.Overall == "" {
		view.Overall = statusLabel(response.Data.Overall.Status)
	}
	if view.Overall == "" {
		view.Overall = "Unknown"
	}
	view.UpdatedAt = response.Data.Overall.GeneratedAt
	view.Services = response.Data.Components
	sort.SliceStable(view.Services, func(i, j int) bool { return view.Services[i].Order < view.Services[j].Order })
	view.Incidents = response.Data.Incidents
	view.Maintenances = response.Data.Maintenances
	view.LookingGlass = "https://lg.6project.org"
	view.PersonalTunnel.Status = "Not configured for this account"
	view.PersonalBGP.Status = "Not enabled for this account"
	view.PersonalVPN.Status = "Not enabled for this account"

	// Account service reads are scoped to this authenticated user. Operational
	// checks are only run for services that the account currently has enabled.
	tunnelData, _, tunnelErr := c.Request("GET", "/tunnel", nil)
	if tunnelErr != nil {
		view.PersonalTunnel = personalTunnelStatus{personalServiceStatus: personalServiceStatus{Status: "Unavailable", Detail: tunnelErr.Error()}}
	} else {
		var tunnelResponse struct {
			Data struct {
				Type     string `json:"tunnel_type"`
				Endpoint string `json:"endpoint"`
				POP      string `json:"server_pop"`
			} `json:"data"`
		}
		if err := json.Unmarshal(tunnelData, &tunnelResponse); err != nil {
			view.PersonalTunnel.Status = "Unavailable"
			view.PersonalTunnel.Detail = "invalid account tunnel response"
		} else {
			view.PersonalPOP = tunnelResponse.Data.POP
			if strings.TrimSpace(tunnelResponse.Data.Type) == "" {
				view.PersonalTunnel.Status = "Not configured for this account"
			} else {
				view.PersonalTunnel.Type = tunnelResponse.Data.Type
				view.PersonalTunnel.Endpoint = tunnelResponse.Data.Endpoint
				view.PersonalTunnel.Status = "Configured · checking your tunnel on its POP"
				checkData, _, checkErr := c.Request("POST", "/tunnel/status", map[string]any{})
				if checkErr != nil {
					view.PersonalTunnel.Status = "Check unavailable"
					view.PersonalTunnel.Detail = checkErr.Error()
				} else {
					var checkResponse struct {
						Data struct {
							Output string `json:"output"`
						} `json:"data"`
					}
					if err := json.Unmarshal(checkData, &checkResponse); err != nil {
						view.PersonalTunnel.Status = "Check unavailable"
						view.PersonalTunnel.Detail = "invalid personal tunnel status response"
					} else {
						view.PersonalTunnel.Status = "Checked on your assigned POP"
						view.PersonalTunnel.Output = checkResponse.Data.Output
					}
				}
			}
		}
	}
	if view.PersonalPOP != "" {
		filterStatusForPOP(&view, view.PersonalPOP)
	} else {
		view.Overall = "POP status unavailable"
		view.Services = nil
		view.Incidents = nil
		view.Maintenances = nil
	}

	vpnData, _, vpnErr := c.Request("GET", "/vpn", nil)
	if vpnErr != nil {
		view.PersonalVPN = personalVPNStatus{personalServiceStatus: personalServiceStatus{Status: "Unavailable", Detail: vpnErr.Error()}}
	} else {
		var vpnResponse struct {
			Data struct {
				Enabled     bool   `json:"enabled"`
				Method      string `json:"method"`
				DownloadURL string `json:"download_url"`
			} `json:"data"`
		}
		if err := json.Unmarshal(vpnData, &vpnResponse); err != nil {
			view.PersonalVPN.Status = "Unavailable"
			view.PersonalVPN.Detail = "invalid account VPN response"
		} else if vpnResponse.Data.Enabled {
			view.PersonalVPN.Status = "Enabled"
			view.PersonalVPN.Method = vpnResponse.Data.Method
			if safeVPNLink(vpnResponse.Data.DownloadURL) {
				view.PersonalVPN.DownloadURL = vpnResponse.Data.DownloadURL
			}
		} else {
			view.PersonalVPN.Status = "Not enabled for this account"
		}
	}

	bgpData, _, bgpErr := c.Request("GET", "/bgp", nil)
	if bgpErr != nil {
		view.PersonalBGP = personalBGPStatus{Status: "Unavailable", Detail: bgpErr.Error()}
		return view, nil
	}
	var bgpResponse struct {
		Data struct {
			ASN     string `json:"asn"`
			Enabled bool   `json:"enabled"`
		} `json:"data"`
	}
	if err := json.Unmarshal(bgpData, &bgpResponse); err != nil {
		view.PersonalBGP = personalBGPStatus{Status: "Unavailable", Detail: "invalid account BGP response"}
		return view, nil
	}
	if !bgpResponse.Data.Enabled || bgpResponse.Data.ASN == "" {
		view.PersonalBGP = personalBGPStatus{Status: "Not enabled for this account", ASN: bgpResponse.Data.ASN}
		return view, nil
	}
	view.PersonalBGP = personalBGPStatus{Status: "Enabled · checking your POP session", ASN: bgpResponse.Data.ASN}
	checkData, _, checkErr := c.Request("POST", "/bgp/status", map[string]any{})
	if checkErr != nil {
		view.PersonalBGP.Status = "Check unavailable"
		view.PersonalBGP.Detail = checkErr.Error()
		return view, nil
	}
	var checkResponse struct {
		Data struct {
			Output string `json:"output"`
		} `json:"data"`
	}
	if err := json.Unmarshal(checkData, &checkResponse); err != nil {
		view.PersonalBGP.Status = "Check unavailable"
		view.PersonalBGP.Detail = "invalid personal BGP status response"
		return view, nil
	}
	view.PersonalBGP.Status = "Checked on your assigned POP"
	view.PersonalBGP.Output = checkResponse.Data.Output
	return view, nil
}

func filterStatusForPOP(view *statusView, pop string) {
	location := strings.TrimSpace(pop)
	if parts := strings.Split(location, " - "); len(parts) > 1 {
		location = strings.TrimSpace(parts[len(parts)-1])
	}
	needle := strings.ToLower(location)
	filtered := make([]statusService, 0, len(view.Services))
	popStatus := "Unknown"
	for _, service := range view.Services {
		name := strings.ToLower(service.Name)
		if needle != "" && strings.Contains(name, needle) {
			filtered = append(filtered, service)
			popStatus = statusLabel(service.Status)
		}
	}
	view.Services = filtered
	if popStatus != "Unknown" {
		view.Overall = popStatus
	} else {
		view.Overall = "POP status unavailable"
	}
	incidents := make([]statusIncident, 0, len(view.Incidents))
	for _, incident := range view.Incidents {
		if needle != "" && strings.Contains(strings.ToLower(incident.Name), needle) {
			incidents = append(incidents, incident)
		}
	}
	view.Incidents = incidents
	maintenance := make([]statusMaintenance, 0, len(view.Maintenances))
	for _, item := range view.Maintenances {
		if needle != "" && strings.Contains(strings.ToLower(item.Name), needle) {
			maintenance = append(maintenance, item)
		}
	}
	view.Maintenances = maintenance
}

func statusLabel(raw string) string {
	normalized := strings.TrimSpace(raw)
	switch strings.ToUpper(normalized) {
	case "UP", "OPERATIONAL":
		return "Operational"
	case "DEGRADED":
		return "Degraded"
	case "DISRUPTED":
		return "Disrupted"
	case "DOWN":
		return "Outage"
	case "NOTICE", "MAINTENANCE", "UNDER_MAINTENANCE", "UNDERMAINTENANCE":
		return "Maintenance"
	case "ONGOING", "INVESTIGATING", "IDENTIFIED", "MONITORING":
		return strings.ToLower(normalized[:1]) + strings.ToLower(normalized[1:])
	case "RESOLVED", "FIXED":
		return "Restored"
	case "COMPLETED", "CLOSED":
		return "Closed"
	default:
		return "Unknown"
	}
}

func printStatus(view statusView, jsonOutput bool) error {
	if jsonOutput {
		data, err := json.Marshal(view)
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Println(style("\n6PROJECT STATUS", "\x1b[1;36m"))
	fmt.Printf("  Overall: %s\n", view.Overall)
	if view.UpdatedAt != "" {
		fmt.Printf("  Updated: %s\n", view.UpdatedAt)
	}
	fmt.Println(style("\n  SERVICES", "\x1b[36m"))
	if len(view.Services) == 0 {
		fmt.Println("    Service data unavailable.")
	}
	for _, service := range view.Services {
		fmt.Printf("    %-28s %s\n", service.Name, statusLabel(service.Status))
		for _, period := range []string{"7d", "30d", "90d"} {
			metric, ok := service.Availability[period]
			if !ok || metric.Checks == 0 || metric.Availability == nil || (metric.CoveragePct != nil && *metric.CoveragePct < 95) {
				continue
			}
			coverage := ""
			if metric.CoveragePct != nil {
				coverage = fmt.Sprintf(" · %.1f%% coverage", *metric.CoveragePct)
			}
			fmt.Printf("      %s: %.2f%% (%d checks%s)\n", period, *metric.Availability, metric.Checks, coverage)
		}
	}
	fmt.Println(style("\n  INCIDENTS / PAST INCIDENTS", "\x1b[36m"))
	if len(view.Incidents) == 0 {
		fmt.Println("    No incidents.")
	}
	for _, incident := range view.Incidents {
		fmt.Printf("    %-32s %s", incident.Name, statusLabel(incident.Status))
		if incident.StartedAt != "" {
			fmt.Printf(" · started %s", incident.StartedAt)
		}
		fmt.Println()
	}
	if len(view.Maintenances) > 0 {
		fmt.Println(style("\n  MAINTENANCE", "\x1b[36m"))
		for _, item := range view.Maintenances {
			fmt.Printf("    %s · %s", item.Name, item.Status)
			if item.ScheduledStart != "" || item.ScheduledEnd != "" {
				fmt.Printf(" · %s to %s", item.ScheduledStart, item.ScheduledEnd)
			}
			fmt.Println()
		}
	}
	fmt.Printf("\n  Looking Glass: %s\n", view.LookingGlass)
	if view.PersonalPOP != "" {
		fmt.Printf("\n  Your POP: %s\n", view.PersonalPOP)
	}
	fmt.Println(style("\n  YOUR TUNNEL STATUS", "\x1b[36m"))
	if view.PersonalTunnel.Type != "" {
		fmt.Printf("    Type: %s\n", view.PersonalTunnel.Type)
	}
	if view.PersonalTunnel.Endpoint != "" {
		fmt.Printf("    Endpoint: %s\n", view.PersonalTunnel.Endpoint)
	}
	fmt.Printf("    %s\n", view.PersonalTunnel.Status)
	if view.PersonalTunnel.Detail != "" {
		fmt.Printf("    %s\n", view.PersonalTunnel.Detail)
	}
	if view.PersonalTunnel.Output != "" {
		fmt.Println(view.PersonalTunnel.Output)
	}
	fmt.Println(style("\n  YOUR BGP STATUS", "\x1b[36m"))
	if view.PersonalBGP.ASN != "" {
		fmt.Printf("    ASN: %s\n", view.PersonalBGP.ASN)
	}
	fmt.Printf("    %s\n", view.PersonalBGP.Status)
	if view.PersonalBGP.Detail != "" {
		fmt.Printf("    %s\n", view.PersonalBGP.Detail)
	}
	if view.PersonalBGP.Output != "" {
		fmt.Println(view.PersonalBGP.Output)
	}
	fmt.Println(style("\n  YOUR VPN STATUS", "\x1b[36m"))
	if view.PersonalVPN.Method != "" {
		fmt.Printf("    Method: %s\n", view.PersonalVPN.Method)
	}
	fmt.Printf("    %s\n", view.PersonalVPN.Status)
	if view.PersonalVPN.Detail != "" {
		fmt.Printf("    %s\n", view.PersonalVPN.Detail)
	}
	if view.PersonalVPN.DownloadURL != "" {
		fmt.Printf("    Configuration: %s\n", view.PersonalVPN.DownloadURL)
	}
	return nil
}

func vpnStatus(c *client.Client, jsonOutput bool) error {
	data, _, err := c.Request("GET", "/vpn", nil)
	if err != nil {
		return err
	}
	var response struct {
		Data struct {
			Enabled     bool   `json:"enabled"`
			Method      string `json:"method"`
			DownloadURL string `json:"download_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return errors.New("invalid account VPN response")
	}
	result := map[string]string{"status": "Not enabled for this account"}
	if response.Data.Enabled {
		result["status"] = "Enabled"
		result["method"] = response.Data.Method
		if safeVPNLink(response.Data.DownloadURL) {
			result["download_url"] = response.Data.DownloadURL
		}
	}
	if jsonOutput {
		encoded, err := json.Marshal(result)
		if err != nil {
			return err
		}
		fmt.Println(string(encoded))
		return nil
	}
	fmt.Println(style("VPN STATUS", "\x1b[1;36m"))
	fmt.Printf("  %s\n", result["status"])
	if result["method"] != "" {
		fmt.Printf("  Method: %s\n", result["method"])
	}
	if result["download_url"] != "" {
		fmt.Printf("  Configuration: %s\n", result["download_url"])
	}
	return nil
}

func auth(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: 6project auth login|logout|status")
	}
	switch args[0] {
	case "logout":
		if err := config.Clear(); err != nil {
			return err
		}
		fmt.Println("Local API credentials removed.")
		return nil
	case "status":
		c, err := config.Load()
		if err != nil {
			return err
		}
		fmt.Printf("Authenticated username: %s\nAPI: %s\n", c.Username, c.APIURL)
		return nil
	case "login":
		fs := flag.NewFlagSet("auth login", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		username := fs.String("username", "", "Dashboard username")
		tokenFile := fs.String("token-file", "", "Read token from a local file")
		tokenStdin := fs.Bool("token-stdin", false, "Read token from stdin")
		apiURL := fs.String("api-url", defaultAPI, "6Project API base URL")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *username == "" {
			return errors.New("--username is required")
		}
		if (*tokenFile == "") == !*tokenStdin {
			return errors.New("choose exactly one of --token-file or --token-stdin")
		}
		var token string
		if *tokenStdin {
			line, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return err
			}
			token = strings.TrimSpace(line)
		} else {
			b, err := os.ReadFile(*tokenFile)
			if err != nil {
				return err
			}
			token = strings.TrimSpace(string(b))
		}
		c, err := client.New(*apiURL, *username, token)
		if err != nil {
			return err
		}
		body, _, err := c.Request("GET", "/me", nil)
		if err != nil {
			return fmt.Errorf("credential verification failed: %w", err)
		}
		var response struct {
			Data struct {
				Username string `json:"username"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &response); err != nil || !strings.EqualFold(response.Data.Username, *username) {
			return errors.New("API returned an unexpected account identity")
		}
		if err := config.Save(config.Config{Username: *username, Token: token, APIURL: strings.TrimRight(*apiURL, "/")}); err != nil {
			return err
		}
		fmt.Printf("Signed in as %s. Credentials stored in the current user's config directory.\n", *username)
		return nil
	default:
		return errors.New("usage: 6project auth login|logout|status")
	}
}

func command(c *client.Client, args []string, jsonOutput, yes bool) error {
	if len(args) == 0 {
		help()
		return nil
	}
	if args[0] == "status" {
		if len(args) != 1 {
			return errors.New("usage: 6project status")
		}
		view, err := loadStatus(c)
		if err != nil {
			return err
		}
		return printStatus(view, jsonOutput)
	}
	var method, path string
	var body any
	destructive := ""
	switch args[0] {
	case "profile", "account":
		method, path = "GET", "/overview"
	case "actions":
		method, path = "GET", "/actions"
	case "tunnel":
		if len(args) < 2 {
			return errors.New("usage: tunnel show|status|create|endpoint|delete")
		}
		switch args[1] {
		case "show":
			method, path = "GET", "/tunnel"
		case "status":
			if len(args) != 2 {
				return errors.New("usage: tunnel status")
			}
			method, path, body = "POST", "/tunnel/status", map[string]any{}
		case "delete":
			destructive = "Delete the active tunnel"
			method, path, body = "POST", "/tunnel/delete", map[string]any{}
		case "create":
			fs := flag.NewFlagSet("tunnel create", flag.ContinueOnError)
			typ := fs.String("type", "", "GRE, GRE6, SIT or IP6IP6")
			endpoint := fs.String("endpoint", "", "Remote endpoint")
			if err := fs.Parse(args[2:]); err != nil {
				return err
			}
			if *typ == "" || *endpoint == "" {
				return errors.New("tunnel create requires --type and --endpoint")
			}
			method, path, body = "POST", "/tunnel", map[string]string{"tunnel_type": strings.ToUpper(*typ), "endpoint": *endpoint}
		case "endpoint":
			fs := flag.NewFlagSet("tunnel endpoint", flag.ContinueOnError)
			endpoint := fs.String("value", "", "New remote endpoint")
			if err := fs.Parse(args[2:]); err != nil {
				return err
			}
			if *endpoint == "" {
				return errors.New("tunnel endpoint requires --value")
			}
			method, path, body = "POST", "/tunnel/endpoint", map[string]string{"endpoint": *endpoint}
		default:
			return errors.New("unknown tunnel operation")
		}
	case "vpn":
		if len(args) < 2 {
			return errors.New("usage: vpn show|status|link|enable|disable")
		}
		switch args[1] {
		case "status":
			if len(args) != 2 {
				return errors.New("usage: vpn status")
			}
			return vpnStatus(c, jsonOutput)
		case "show":
			method, path = "GET", "/vpn"
		case "link":
			method, path = "GET", "/vpn"
		case "disable":
			destructive = "Disable VPN access"
			method, path, body = "POST", "/vpn/disable", map[string]any{}
		case "enable":
			fs := flag.NewFlagSet("vpn enable", flag.ContinueOnError)
			methodName := fs.String("method", "", "openvpn or wireguard")
			dns := fs.String("dns-provider", "cloudflare", "DNS provider")
			if err := fs.Parse(args[2:]); err != nil {
				return err
			}
			if *methodName == "" {
				return errors.New("vpn enable requires --method")
			}
			method, path, body = "POST", "/vpn/create", map[string]string{"method": strings.ToLower(*methodName), "dns_provider": *dns}
		default:
			return errors.New("unknown VPN operation")
		}
	case "bgp":
		if len(args) < 2 {
			return errors.New("usage: bgp show|status|routes|enable|disable|route-mode")
		}
		switch args[1] {
		case "show":
			method, path = "GET", "/bgp"
		case "status", "routes":
			if len(args) != 2 {
				return fmt.Errorf("usage: bgp %s", args[1])
			}
			method, path, body = "POST", "/bgp/"+args[1], map[string]any{}
		case "enable", "disable":
			if args[1] == "disable" {
				destructive = "Disable BGP"
			}
			method, path, body = "POST", "/bgp/"+args[1], map[string]any{}
		case "route-mode":
			if len(args) != 3 {
				return errors.New("usage: bgp route-mode none|default|full")
			}
			method, path, body = "POST", "/bgp/route-mode", map[string]string{"mode": args[2]}
		default:
			return errors.New("unknown BGP operation")
		}
	case "rdns":
		if len(args) < 2 {
			return errors.New("usage: rdns list|add|delete|nameservers")
		}
		switch args[1] {
		case "list":
			method, path = "GET", "/rdns"
		case "add":
			fs := flag.NewFlagSet("rdns add", flag.ContinueOnError)
			ip := fs.String("ip", "", "IPv6 address in your assigned prefix")
			target := fs.String("target", "", "PTR hostname")
			if err := fs.Parse(args[2:]); err != nil {
				return err
			}
			if *ip == "" || *target == "" {
				return errors.New("rdns add requires --ip and --target")
			}
			method, path, body = "POST", "/rdns/"+url.PathEscape(*ip)+"/add", map[string]string{"target": *target}
		case "delete":
			if len(args) != 3 {
				return errors.New("usage: rdns delete RECORD_ID")
			}
			destructive = "Queue deletion of PTR record " + args[2]
			method, path, body = "POST", "/rdns/"+url.PathEscape(args[2])+"/delete", map[string]any{}
		case "nameservers":
			if len(args) < 3 {
				return errors.New("usage: rdns nameservers show|set --servers NS1,NS2[,NS3,NS4]|delete")
			}
			switch args[2] {
			case "show":
				method, path = "GET", "/rdns/routed48-nameservers"
			case "set":
				fs := flag.NewFlagSet("rdns nameservers set", flag.ContinueOnError)
				servers := fs.String("servers", "", "Two to four comma-separated DNS hostnames")
				if err := fs.Parse(args[3:]); err != nil {
					return err
				}
				values, parseErr := parseNameserverList(*servers)
				if parseErr != nil {
					return parseErr
				}
				destructive = "Queue routed /48 nameserver delegation update"
				method, path, body = "POST", "/rdns/routed48-nameservers", map[string][]string{"nameservers": values}
			case "delete":
				destructive = "Queue removal of routed /48 nameserver delegation"
				method, path, body = "POST", "/rdns/routed48-nameservers/delete", map[string]any{}
			default:
				return errors.New("unknown routed /48 nameserver operation")
			}
		default:
			return errors.New("unknown rDNS operation")
		}
	case "globalping":
		if len(args) < 2 {
			return errors.New("usage: globalping create|get")
		}
		switch args[1] {
		case "get":
			if len(args) != 3 {
				return errors.New("usage: globalping get MEASUREMENT_ID")
			}
			method, path = "GET", "/globalping/"+url.PathEscape(args[2])
		case "create":
			fs := flag.NewFlagSet("globalping create", flag.ContinueOnError)
			target := fs.String("target", "", "IPv4, IPv6, or hostname")
			countries := fs.String("countries", "", "Comma-separated ISO 3166-1 alpha-2 countries")
			limit := fs.Int("limit", 0, "Maximum probes (API limit applies)")
			if err := fs.Parse(args[2:]); err != nil {
				return err
			}
			if *target == "" || *countries == "" {
				return errors.New("globalping create requires --target and --countries")
			}
			locations := make([]map[string]string, 0)
			for _, country := range strings.Split(*countries, ",") {
				country = strings.ToUpper(strings.TrimSpace(country))
				if country != "" {
					locations = append(locations, map[string]string{"country": country})
				}
			}
			request := map[string]any{"type": "ping", "target": *target, "locations": locations}
			if *limit > 0 {
				request["limit"] = *limit
			}
			method, path, body = "POST", "/globalping", request
		default:
			return errors.New("unknown GlobalPing operation")
		}
	default:
		return errors.New("unknown command; run `6project help`")
	}
	if destructive != "" && !confirm(destructive, yes) {
		fmt.Println("Cancelled; no API request was sent.")
		return nil
	}
	var data []byte
	var status int
	var err error
	if method == "POST" && isTerminal() && !jsonOutput {
		data, status, err = withSpinner("Submitting request to 6Project API", func() ([]byte, int, error) { return c.Request(method, path, body) })
	} else {
		data, status, err = c.Request(method, path, body)
	}
	if err != nil {
		return err
	}
	if isTerminal() && !jsonOutput {
		if method == "POST" {
			checkpoint(1, 2, "API authentication, account binding, and scope accepted")
			checkpoint(2, 2, fmt.Sprintf("Server returned HTTP %d; response below is authoritative", status))
			if status == 202 {
				fmt.Println("  Note: HTTP 202 means accepted; verify final service state in the returned data or dashboard.")
			}
		} else {
			checkpoint(1, 1, fmt.Sprintf("Authenticated API response received (HTTP %d)", status))
		}
	}
	if args[0] == "vpn" && args[1] == "link" {
		var payload struct {
			Data struct {
				Enabled bool   `json:"enabled"`
				URL     string `json:"download_url"`
			} `json:"data"`
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			return err
		}
		if !payload.Data.Enabled || payload.Data.URL == "" {
			return errors.New("VPN is not active or no configuration link is available")
		}
		if !safeVPNLink(payload.Data.URL) {
			return errors.New("API returned a non-6Project VPN URL; refusing to display it")
		}
		if jsonOutput {
			b, _ := json.Marshal(map[string]string{"download_url": payload.Data.URL})
			fmt.Println(string(b))
		} else {
			fmt.Println(style("VPN CONFIGURATION LINK", "\x1b[1;36m"))
			fmt.Println(payload.Data.URL)
		}
		return nil
	}
	return printResponse(data, args, jsonOutput)
}

func parseNameserverList(raw string) ([]string, error) {
	values := make([]string, 0, 4)
	seen := map[string]bool{}
	for _, server := range strings.Split(raw, ",") {
		server = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(server), "."))
		if server == "" {
			continue
		}
		if seen[server] {
			return nil, errors.New("nameserver hostnames must be unique")
		}
		seen[server] = true
		values = append(values, server)
	}
	if len(values) < 2 || len(values) > 4 {
		return nil, errors.New("rdns nameservers set requires --servers with two to four comma-separated hostnames")
	}
	return values, nil
}

func printResponse(data []byte, args []string, jsonOutput bool) error {
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	if jsonOutput {
		out, err := json.Marshal(parsed)
		if err != nil {
			return err
		}
		fmt.Println(string(out))
		return nil
	}
	title := strings.ToUpper(args[0])
	if len(args) > 1 {
		title += " / " + strings.ToUpper(args[1])
	}
	fmt.Println(style("\n"+title, "\x1b[1;36m"))
	if m, ok := parsed.(map[string]any); ok {
		if rows, ok := m["data"].([]any); ok {
			printRows(rows)
			return nil
		}
		if dataMap, ok := m["data"].(map[string]any); ok {
			for _, section := range []string{"account", "tunnel", "vpn", "bgp"} {
				if value, found := dataMap[section]; found {
					printSection(section, value)
				}
			}
			if len(dataMap) == 0 {
				fmt.Println("  No data.")
			}
			if _, found := dataMap["account"]; found {
				return nil
			}
			if _, found := dataMap["tunnel"]; found {
				return nil
			}
			if _, found := dataMap["vpn"]; found {
				return nil
			}
			if _, found := dataMap["bgp"]; found {
				return nil
			}
			if rows, ok := dataMap["records"].([]any); ok {
				printRows(rows)
				return nil
			}
			if rows, ok := dataMap["rdns"].([]any); ok {
				printRows(rows)
				return nil
			}
			if output, ok := dataMap["output"].(string); ok {
				fmt.Println(output)
				return nil
			}
			if !containsAnySection(dataMap) {
				printSection("data", dataMap)
				return nil
			}
		}
	}
	pretty, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(pretty))
	return nil
}

func printSection(name string, value any) {
	fmt.Println(style("\n  "+strings.ToUpper(name), "\x1b[36m"))
	m, ok := value.(map[string]any)
	if !ok {
		printValue("value", value, 2)
		return
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		printValue(strings.ReplaceAll(key, "_", " "), m[key], 2)
	}
}

func printValue(key string, value any, indent int) {
	if value == nil || value == "" {
		return
	}
	prefix := strings.Repeat(" ", indent)
	switch item := value.(type) {
	case map[string]any:
		fmt.Printf("%s%s\n", prefix, style(strings.ToUpper(key), "\x1b[36m"))
		keys := make([]string, 0, len(item))
		for child := range item {
			keys = append(keys, child)
		}
		sort.Strings(keys)
		for _, child := range keys {
			printValue(strings.ReplaceAll(child, "_", " "), item[child], indent+2)
		}
	case []any:
		fmt.Printf("%s%s (%d)\n", prefix, key, len(item))
		for _, row := range item {
			if nested, ok := row.(map[string]any); ok {
				nestedKeys := make([]string, 0, len(nested))
				for child := range nested {
					nestedKeys = append(nestedKeys, child)
				}
				sort.Strings(nestedKeys)
				for _, child := range nestedKeys {
					printValue(child, nested[child], indent+2)
				}
				fmt.Println()
			} else {
				printValue("item", row, indent+2)
			}
		}
	default:
		fmt.Printf("%s%-24s %v\n", prefix, key, value)
	}
}

func containsAnySection(data map[string]any) bool {
	for _, key := range []string{"account", "tunnel", "vpn", "bgp"} {
		if _, ok := data[key]; ok {
			return true
		}
	}
	return false
}

func printRows(rows []any) {
	if len(rows) == 0 {
		fmt.Println("  No records.")
		return
	}
	for _, row := range rows {
		if m, ok := row.(map[string]any); ok {
			fmt.Printf("  %-18v %-36v %-24v %v\n", m["status"], m["ip"], m["target"], m["id"])
		}
	}
}

func safeVPNLink(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "6project.org" || strings.HasSuffix(h, ".6project.org")
}

func style(text, code string) string {
	if os.Getenv("NO_COLOR") != "" || !isTerminal() {
		return text
	}
	return code + text + "\x1b[0m"
}

func checkpoint(step, total int, label string) {
	mark := fmt.Sprintf("[%d/%d]", step, total)
	fmt.Printf("%s %s\n", style(mark, "\x1b[1;32m"), label)
}

func confirm(action string, yes bool) bool {
	if yes {
		return true
	}
	if !isTerminal() {
		fmt.Fprintf(os.Stderr, "Refusing destructive action without a terminal; add --yes to confirm: %s\n", action)
		return false
	}
	fmt.Printf("%s. Continue? [y/N]: ", action)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y") || strings.EqualFold(strings.TrimSpace(line), "yes")
}

func withSpinner(label string, operation func() ([]byte, int, error)) ([]byte, int, error) {
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		frames := []string{"|", "/", "-", "\\"}
		for i := 0; ; i++ {
			select {
			case <-done:
				fmt.Fprint(os.Stderr, "\r\033[2K")
				return
			case <-time.After(110 * time.Millisecond):
				fmt.Fprintf(os.Stderr, "\r%s %s", style(frames[i%len(frames)], "\x1b[36m"), label)
			}
		}
	}()
	data, status, err := operation()
	close(done)
	<-stopped
	return data, status, err
}

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}
func help() {
	banner()
	fmt.Println(style("6Project CLI", "\x1b[1;36m"), "— account and network controls from your terminal")
	fmt.Println("Website: https://6project.org")
	fmt.Println("\nCommands:")
	fmt.Println("  configure                         interactive first-time setup")
	fmt.Println("  auth login --username USER --token-file FILE | --token-stdin")
	fmt.Println("  auth status | logout")
	fmt.Println("  update                            verify and install the latest release")
	fmt.Println("  profile | status")
	fmt.Println("  actions | globalping create|get")
	fmt.Println("  tunnel show | status | create | endpoint | delete")
	fmt.Println("  vpn show | status | link | enable | disable")
	fmt.Println("  bgp show | status | routes | enable | disable | route-mode")
	fmt.Println("  rdns list | add | delete")
	fmt.Println("  rdns nameservers show | set --servers NS1,NS2[,NS3,NS4] | delete (pool /48 only)")
	fmt.Println("  --yes                             confirm destructive operations in scripts")
	fmt.Println("\nAppend --json to a data command for compact JSON output.")
	fmt.Println("API default: https://api.6project.org")
	fmt.Println("\nAll operations are scoped to the authenticated account. Routed Prefix ordering and transport are intentionally dashboard-only.")
}

func banner() {
	logo := `      _____ ____               _           __     _   __     __                      __
     / ___// __ \_________    (_)__  _____/ /_   / | / /__  / /__      ______  _____/ /_______
    / __ \/ /_/ / ___/ __ \  / / _ \/ ___/ __/  /  |/ / _ \/ __/ | /| / / __ \/ ___/ //_/ ___/
   / /_/ / ____/ /  / /_/ / / /  __/ /__/ /_   / /|  /  __/ /_ | |/ |/ / /_/ / /  / ,< (__  )
   \____/_/   /_/   \____/_/ /\___/\___/\__/  /_/ |_/\___/\__/ |__/|__/\____/_/  /_/|_/____/
                        /___/`
	if isTerminal() {
		fmt.Println(style(logo, "\x1b[1;36m"))
	} else {
		fmt.Println(logo)
	}
}
