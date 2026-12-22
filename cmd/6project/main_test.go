package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/MarcoDaa/6Project-CLI/internal/client"
	"github.com/MarcoDaa/6Project-CLI/internal/ui"
)

func TestResolveVersionUsesLinkedOrModuleVersion(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.4"}}
	if got := resolveVersion("v0.1.3", info); got != "v0.1.3" {
		t.Fatalf("linked version got %q, want v0.1.3", got)
	}
	if got := resolveVersion("dev", info); got != "v0.1.4" {
		t.Fatalf("module version got %q, want v0.1.4", got)
	}
	for _, info := range []*debug.BuildInfo{nil, {Main: debug.Module{Version: "(devel)"}}, {Main: debug.Module{}}} {
		if got := resolveVersion("dev", info); got != "dev" {
			t.Fatalf("development version got %q, want dev", got)
		}
	}
}

func TestStatusJSONShapeRemainsMachineReadableAndOmitsUIOnlyRDNS(t *testing.T) {
	view := statusView{Overall: "Operational", PersonalRDNS: personalServiceStatus{Status: "Configured", Detail: "1 PTR record"}}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "personal_rdns") || strings.Contains(string(encoded), "PTR record") {
		t.Fatalf("human-only rDNS field changed JSON status payload: %s", encoded)
	}
}

func TestInteractiveStatusHidesVPNURLAndDisplaysLinkCommand(t *testing.T) {
	var out strings.Builder
	oldUI := cliUI
	cliUI = ui.New(&out, ui.Options{Interactive: true, Color: false, Unicode: false, Width: 80})
	t.Cleanup(func() { cliUI = oldUI })
	view := statusView{
		Overall: "Operational", PersonalPOP: "USA - Dallas", LookingGlass: "https://lg.6project.org",
		PersonalTunnel: personalTunnelStatus{personalServiceStatus: personalServiceStatus{Status: "Configured"}, Type: "GRE6"},
		PersonalBGP:    personalBGPStatus{Status: "Not enabled for this account", ASN: "AS65000"},
		PersonalVPN:    personalVPNStatus{personalServiceStatus: personalServiceStatus{Status: "Enabled"}, Method: "WireGuard", DownloadURL: "https://tb.de.6project.org/secret-profile.zip"},
		PersonalRDNS:   personalServiceStatus{Status: "No PTR records"},
	}
	if err := printStatus(view, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret-profile.zip") {
		t.Fatal("interactive status exposed the personal VPN download URL")
	}
	if !strings.Contains(out.String(), "6project vpn link") {
		t.Fatal("interactive status does not direct the user to the dedicated VPN link command")
	}
}

func TestUpdateNoticeAppearsFromCacheWithoutTTY(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("APPDATA", configHome)
	cacheDir := filepath.Join(configHome, "6project")
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	cacheData, err := json.Marshal(map[string]any{"checked_at": time.Now().UTC(), "latest": "v0.2.0"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "update-check.json"), cacheData, 0600); err != nil {
		t.Fatal(err)
	}
	oldVersion := version
	version = "v0.1.0"
	t.Cleanup(func() { version = oldVersion })
	oldStderr := os.Stderr
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = writer
	t.Cleanup(func() { os.Stderr = oldStderr })
	showUpdateNotice()
	_ = writer.Close()
	os.Stderr = oldStderr
	output, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "Update available: v0.2.0") {
		t.Fatalf("cached update notice missing: %q", output)
	}
}

func TestLoadStatusCombinesPublicAndPersonalServiceStatus(t *testing.T) {
	var tunnelChecks, bgpChecks int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-6Project-Username") != "marco" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing authenticated account headers")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/status":
			_, _ = w.Write([]byte(`{"data":{"overall":{"status":"DEGRADED","generated_at":"2026-12-22T10:00:00Z"},"components":[{"name":"Website","status":"UP","order":1},{"name":"Dallas, Texas","status":"OPERATIONAL","order":2},{"name":"London, England","status":"DOWN","order":3}],"incidents":[{"name":"Dallas, Texas POP maintenance","status":"ONGOING"},{"name":"London, England transit down","status":"ONGOING"}],"maintenances":[],"bgp":{"failed_sessions":[{"pop":"London","session":"GLOBAL_TRANSIT_SECRET","state":"start"}]}}}`))
		case "GET /api/v1/tunnel":
			_, _ = w.Write([]byte(`{"data":{"tunnel_type":"GRE6","endpoint":"2001:db8::20","server_pop":"USA - Dallas"}}`))
		case "POST /api/v1/tunnel/status":
			tunnelChecks++
			_, _ = w.Write([]byte(`{"data":{"command":"status","output":"personal tunnel up"}}`))
		case "GET /api/v1/vpn":
			_, _ = w.Write([]byte(`{"data":{"enabled":true,"method":"wireguard","download_url":"https://tb.de.6project.org/user-wg.zip"}}`))
		case "GET /api/v1/bgp":
			_, _ = w.Write([]byte(`{"data":{"asn":"AS208753","enabled":true}}`))
		case "POST /api/v1/bgp/status":
			bgpChecks++
			_, _ = w.Write([]byte(`{"data":{"command":"status","output":"personal BGP established"}}`))
		default:
			t.Errorf("unexpected API call: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c, err := client.New(server.URL, "marco", "test-token")
	if err != nil {
		t.Fatal(err)
	}
	c.HTTP = server.Client()
	view, err := loadStatus(c)
	if err != nil {
		t.Fatal(err)
	}
	if tunnelChecks != 1 || bgpChecks != 1 {
		t.Fatalf("personal checks called tunnel=%d bgp=%d, want 1 each", tunnelChecks, bgpChecks)
	}
	if view.PersonalTunnel.Status != "Checked on your assigned POP" || !strings.Contains(view.PersonalTunnel.Output, "personal tunnel up") {
		t.Fatalf("unexpected personal tunnel status: %#v", view.PersonalTunnel)
	}
	if view.PersonalBGP.Status != "Checked on your assigned POP" || !strings.Contains(view.PersonalBGP.Output, "personal BGP established") {
		t.Fatalf("unexpected personal BGP status: %#v", view.PersonalBGP)
	}
	if view.PersonalVPN.Status != "Enabled" || view.PersonalVPN.Method != "wireguard" || view.PersonalVPN.DownloadURL != "https://tb.de.6project.org/user-wg.zip" {
		t.Fatalf("unexpected personal VPN status: %#v", view.PersonalVPN)
	}
	if view.PersonalPOP != "USA - Dallas" {
		t.Fatalf("personal POP got %q, want Dallas", view.PersonalPOP)
	}
	if view.Overall != "Operational" || len(view.Services) != 1 || view.Services[0].Name != "Dallas, Texas" {
		t.Fatalf("status was not filtered to the account POP: overall=%q services=%#v", view.Overall, view.Services)
	}
	if len(view.Incidents) != 1 || view.Incidents[0].Name != "Dallas, Texas POP maintenance" {
		t.Fatalf("incidents were not filtered to the account POP: %#v", view.Incidents)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "GLOBAL_TRANSIT_SECRET") || strings.Contains(string(encoded), "London") {
		t.Fatal("status output leaked global BGP sessions or another POP's status")
	}
}

func TestVPNLinkHostValidation(t *testing.T) {
	for _, url := range []string{"https://tb.de.6project.org/profile.zip", "https://6project.org/file.ovpn"} {
		if !safeVPNLink(url) {
			t.Errorf("expected safe 6Project link: %s", url)
		}
	}
	for _, url := range []string{"http://tb.de.6project.org/profile.zip", "https://tb.de.6project.org:9443/file", "https://6project.org.evil.test/file", "https://user@tb.de.6project.org/file", "https://evil.test/file"} {
		if safeVPNLink(url) {
			t.Errorf("accepted unsafe VPN link: %s", url)
		}
	}
}

func TestParseNameserverList(t *testing.T) {
	got, err := parseNameserverList("NS1.Example.net., ns2.example.net")
	if err != nil || len(got) != 2 || got[0] != "ns1.example.net" || got[1] != "ns2.example.net" {
		t.Fatalf("unexpected nameservers: %#v, %v", got, err)
	}
	for _, input := range []string{"ns1.example.net", "ns1.example.net,ns1.example.net.", "ns1.example.net,ns2.example.net,ns3.example.net,ns4.example.net,ns5.example.net"} {
		if _, err := parseNameserverList(input); err == nil {
			t.Errorf("accepted invalid nameserver list %q", input)
		}
	}
}
