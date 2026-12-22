package main

import (
	"runtime/debug"
	"testing"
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
