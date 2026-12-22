package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestSendsBoundIdentityAndIdempotency(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("missing bearer auth")
		}
		if r.Header.Get("X-6Project-Username") != "marco" {
			t.Error("missing username binding")
		}
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("missing idempotency key")
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/vpn/create" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"data":{"updated":true}}`))
	}))
	defer server.Close()
	c, err := New(server.URL+"/api/v1", "marco", "secret")
	if err != nil {
		t.Fatal(err)
	}
	data, status, err := c.Request(http.MethodPost, "/vpn/create", map[string]string{"method": "wireguard"})
	if err != nil || status != 202 {
		t.Fatalf("status=%d err=%v", status, err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsCredentialForwardingAndUnsafeURLs(t *testing.T) {
	if _, err := New("https://example.net/api/v1", "user", "secret"); err == nil {
		t.Fatal("non-6Project API host accepted")
	}
	if _, err := New("http://example.net/api/v1", "user", "secret"); err == nil {
		t.Fatal("non-loopback HTTP API accepted")
	}
	c, err := New("http://127.0.0.1:8000/api/v1", "user", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Request(http.MethodGet, "/../etc/passwd", nil); err == nil {
		t.Fatal("unsafe endpoint accepted")
	}
}

func TestDoesNotFollowRedirects(t *testing.T) {
	targetHit := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetHit = true }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer source.Close()
	c, err := New(source.URL+"/api/v1", "user", "secret")
	if err != nil {
		t.Fatal(err)
	}
	_, status, err := c.Request(http.MethodGet, "/me", nil)
	if err == nil || status != http.StatusFound {
		t.Fatalf("redirect should be returned as error, got status=%d err=%v", status, err)
	}
	if targetHit {
		t.Fatal("credential-bearing request followed a redirect")
	}
}

func TestAPIErrorIncludesRateLimitDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error":"rate_limited","message":"slow down","retry_after":8}`))
	}))
	defer server.Close()
	c, _ := New(server.URL+"/api/v1", "user", "secret")
	_, status, err := c.Request(http.MethodGet, "/me", nil)
	if status != 429 || err == nil || !strings.Contains(err.Error(), "slow down") {
		t.Fatalf("status=%d err=%v", status, err)
	}
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.RetryAfter != "8" {
		t.Fatalf("unexpected retry details: %#v", err)
	}
}
