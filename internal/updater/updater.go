package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/MarcoDaa/6Project-CLI/internal/config"
	"github.com/MarcoDaa/6Project-CLI/internal/ui"
	"golang.org/x/term"
)

const releaseAPI = "https://api.github.com/repos/MarcoDaa/6Project-CLI/releases/latest"
const maxReleaseBytes = 100 << 20

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}
type release struct {
	Tag    string  `json:"tag_name"`
	Assets []asset `json:"assets"`
}
type cache struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
}

var errNoRelease = errors.New("no published 6Project CLI release is available yet")

func client() *http.Client {
	return &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || !safeGitHubHost(req.URL.Hostname()) || req.URL.Scheme != "https" {
			return errors.New("release redirect rejected")
		}
		return nil
	}}
}

func safeGitHubHost(host string) bool {
	host = strings.ToLower(host)
	return host == "api.github.com" || host == "github.com" || host == "objects.githubusercontent.com" || host == "release-assets.githubusercontent.com" || strings.HasSuffix(host, ".githubusercontent.com")
}

func fetchRelease() (release, error) {
	req, err := http.NewRequest(http.MethodGet, releaseAPI, nil)
	if err != nil {
		return release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "6Project-CLI")
	resp, err := client().Do(req)
	if err != nil {
		return release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return release{}, errNoRelease
	}
	if resp.StatusCode != http.StatusOK {
		return release{}, fmt.Errorf("GitHub release check returned HTTP %d", resp.StatusCode)
	}
	var r release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return release{}, errors.New("invalid latest-release response")
	}
	if r.Tag == "" {
		return release{}, errors.New("latest release has no version tag")
	}
	return r, nil
}

func Check(current string) (string, error) {
	path, err := config.Path()
	if err != nil {
		return "", err
	}
	cachePath := filepath.Join(filepath.Dir(path), "update-check.json")
	if data, readErr := os.ReadFile(cachePath); readErr == nil {
		var saved cache
		if json.Unmarshal(data, &saved) == nil && saved.Latest != "" {
			maxAge := 5 * time.Minute
			if saved.Latest == "none" {
				maxAge = 10 * time.Minute
			}
			if time.Since(saved.CheckedAt) < maxAge {
				if saved.Latest == "none" {
					return "", nil
				}
				if newer(saved.Latest, current) {
					return saved.Latest, nil
				}
				return "", nil
			}
		}
	}
	r, err := fetchRelease()
	if err != nil {
		if errors.Is(err, errNoRelease) {
			_ = os.MkdirAll(filepath.Dir(cachePath), 0700)
			data, _ := json.Marshal(cache{CheckedAt: time.Now().UTC(), Latest: "none"})
			_ = os.WriteFile(cachePath, data, 0600)
			return "", nil
		}
		return "", err
	}
	data, _ := json.Marshal(cache{CheckedAt: time.Now().UTC(), Latest: r.Tag})
	_ = os.MkdirAll(filepath.Dir(cachePath), 0700)
	_ = os.WriteFile(cachePath, data, 0600)
	if newer(r.Tag, current) {
		return r.Tag, nil
	}
	return "", nil
}

func newer(latest, current string) bool {
	parse := func(s string) []int {
		s = strings.TrimPrefix(strings.TrimSpace(s), "v")
		parts := strings.SplitN(s, "-", 2)[0]
		raw := strings.Split(parts, ".")
		out := make([]int, 3)
		for i := 0; i < len(raw) && i < 3; i++ {
			out[i], _ = strconv.Atoi(raw[i])
		}
		return out
	}
	a, b := parse(latest), parse(current)
	if current == "" || current == "dev" {
		return true
	}
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func platformAsset() string {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	return "6project-" + runtime.GOOS + "-" + runtime.GOARCH + ext
}

func getAsset(url string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if req.URL.Scheme != "https" || !safeGitHubHost(req.URL.Hostname()) || req.URL.User != nil || req.URL.Fragment != "" {
		return nil, errors.New("release asset host rejected")
	}
	resp, err := client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release asset returned HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("release asset exceeds size limit")
	}
	return b, nil
}

func Install(current string, plain ...bool) error {
	noColor := len(plain) > 0 && plain[0]
	r, err := fetchRelease()
	if err != nil {
		return err
	}
	if !newer(r.Tag, current) {
		printUpdateMessage("success", fmt.Sprintf("6Project CLI is up to date (%s).", current), noColor)
		return nil
	}
	var binURL, checksumURL string
	for _, item := range r.Assets {
		if item.Name == platformAsset() {
			binURL = item.URL
		}
		if item.Name == "checksums.txt" {
			checksumURL = item.URL
		}
	}
	if binURL == "" || checksumURL == "" {
		return fmt.Errorf("release %s does not provide a verified %s asset and checksums.txt", r.Tag, platformAsset())
	}
	checksums, err := getAsset(checksumURL, 1<<20)
	if err != nil {
		return err
	}
	binary, err := getAsset(binURL, maxReleaseBytes)
	if err != nil {
		return err
	}
	actual := sha256.Sum256(binary)
	expected := ""
	for _, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == platformAsset() {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if len(expected) != 64 || !strings.EqualFold(expected, hex.EncodeToString(actual[:])) {
		return errors.New("release checksum verification failed; binary was not installed")
	}
	if !validBinary(binary) {
		return errors.New("release binary format does not match this platform; update aborted")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, ".6project-update-*")
	if err != nil {
		return fmt.Errorf("cannot stage update beside the executable: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(binary); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Chmod(tmpPath, 0755); err != nil && runtime.GOOS != "windows" {
		os.Remove(tmpPath)
		return err
	}
	if runtime.GOOS == "windows" {
		return scheduleWindowsReplace(exe, tmpPath, r.Tag)
	}
	if err := os.Rename(tmpPath, exe); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("verified update staged but atomic replacement failed: %w", err)
	}
	printUpdateMessage("success", fmt.Sprintf("Updated 6Project CLI to %s.", r.Tag), noColor)
	return nil
}

func printUpdateMessage(kind, message string, forceNoColor bool) {
	fd := int(os.Stdout.Fd())
	interactive := term.IsTerminal(fd)
	if !interactive {
		fmt.Println(message)
		return
	}
	noColor := forceNoColor || os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb")
	theme := ui.New(os.Stdout, ui.Options{Interactive: true, Color: !noColor, Unicode: !strings.EqualFold(os.Getenv("TERM"), "dumb") && os.Getenv("6PROJECT_ASCII") == ""})
	fmt.Fprintf(os.Stdout, "%s %s\n", theme.Style(kind, theme.Glyph("✓", "ok")), ui.SanitizeText(message))
}

func validBinary(data []byte) bool {
	switch runtime.GOOS {
	case "windows":
		return len(data) >= 2 && string(data[:2]) == "MZ"
	case "linux":
		return len(data) >= 4 && string(data[:4]) == "\x7fELF"
	case "darwin":
		if len(data) < 4 {
			return false
		}
		magic := hex.EncodeToString(data[:4])
		return magic == "feedface" || magic == "cefaedfe" || magic == "feedfacf" || magic == "cffaedfe" || magic == "cafebabe" || magic == "bebafeca"
	default:
		return false
	}
}

func scheduleWindowsReplace(exe, staged, tag string) error {
	probe, err := os.CreateTemp(filepath.Dir(exe), ".6project-write-check-*")
	if err != nil {
		os.Remove(staged)
		return fmt.Errorf("cannot update this install location: %w", err)
	}
	probe.Close()
	os.Remove(probe.Name())
	script := filepath.Join(os.TempDir(), "6project-update-"+strconv.Itoa(os.Getpid())+".ps1")
	contents := `param([string]$Target,[string]$Replacement,[int]$ParentPid)
try { Wait-Process -Id $ParentPid -ErrorAction SilentlyContinue; Move-Item -LiteralPath $Replacement -Destination $Target -Force; Remove-Item -LiteralPath $PSCommandPath -Force; exit 0 }
catch { Write-Error $_; exit 1 }
`
	if err := os.WriteFile(script, []byte(contents), 0600); err != nil {
		os.Remove(staged)
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script, exe, staged, strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		os.Remove(staged)
		os.Remove(script)
		return err
	}
	fmt.Printf("Verified update %s staged. Windows will replace the executable after this command exits; run `6project version` again to verify.\n", tag)
	return nil
}
