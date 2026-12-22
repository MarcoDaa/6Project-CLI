package client

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL, Username, Token string
	HTTP                     *http.Client
}
type APIError struct {
	Status        int
	Code, Message string
	RetryAfter    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("API %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("API %d: %s", e.Status, e.Code)
}

func New(base, username, token string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, errors.New("invalid API URL")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"))) {
		return nil, errors.New("API URL must use HTTPS (HTTP is allowed only for loopback tests)")
	}
	if u.Scheme == "https" && strings.ToLower(u.Hostname()) != "api.6project.org" {
		return nil, errors.New("refusing to send credentials to a non-6Project API host")
	}
	if u.Scheme == "https" && u.Port() != "" && u.Port() != "443" {
		return nil, errors.New("refusing a non-standard port for the production API")
	}
	apiPath := strings.TrimRight(u.Path, "/")
	if apiPath == "" {
		apiPath = "/api/v1"
	}
	if apiPath != "/api/v1" {
		return nil, errors.New("API URL path must be /api/v1 or the API host root")
	}
	if u.Host == "" || username == "" || token == "" {
		return nil, errors.New("API URL, username and token are required")
	}
	return &Client{BaseURL: u.Scheme + "://" + u.Host + apiPath, Username: username, Token: token, HTTP: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) Request(method, endpoint string, body any) (json.RawMessage, int, error) {
	if !strings.HasPrefix(endpoint, "/") || strings.Contains(endpoint, "..") || strings.ContainsAny(endpoint, "?#\\") {
		return nil, 0, errors.New("invalid API endpoint")
	}
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.BaseURL+endpoint, reader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-6Project-Username", c.Username)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method == http.MethodPost {
		req.Header.Set("Idempotency-Key", randomKey())
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(b) > 1<<20 {
		return nil, resp.StatusCode, errors.New("API response exceeds 1 MiB limit")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var payload struct {
			Error      string `json:"error"`
			Message    string `json:"message"`
			RetryAfter any    `json:"retry_after"`
		}
		_ = json.Unmarshal(b, &payload)
		retry := ""
		if payload.RetryAfter != nil {
			retry = fmt.Sprint(payload.RetryAfter)
		}
		return nil, resp.StatusCode, &APIError{Status: resp.StatusCode, Code: payload.Error, Message: payload.Message, RetryAfter: retry}
	}
	return json.RawMessage(b), resp.StatusCode, nil
}

func randomKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("request-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
