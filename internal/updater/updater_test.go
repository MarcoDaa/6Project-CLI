package updater

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestVersionComparison(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v1.2.0", "v1.1.9", true}, {"v1.2.0", "v1.2.0", false}, {"v1.2.1", "v1.2.0", true}, {"v0.9.9", "v1.0.0", false}, {"v1.0.0", "dev", true},
	}
	for _, tc := range cases {
		if got := newer(tc.latest, tc.current); got != tc.want {
			t.Errorf("newer(%q,%q)=%v want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestCheckKeepsAnnouncingCachedUpdateOnEveryInvocation(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("APPDATA", configHome)
	cacheDir := filepath.Join(configHome, "6project")
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(cache{CheckedAt: time.Now().UTC(), Latest: "v0.2.0"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "update-check.json"), saved, 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		latest, err := Check("v0.1.0")
		if err != nil || latest != "v0.2.0" {
			t.Fatalf("check %d returned latest=%q err=%v; want cached v0.2.0", i+1, latest, err)
		}
	}
}

func TestBinaryFormatValidation(t *testing.T) {
	var valid []byte
	switch runtime.GOOS {
	case "linux":
		valid = []byte("\x7fELFtest")
	case "windows":
		valid = []byte("MZtest")
	case "darwin":
		valid = []byte{0xcf, 0xfa, 0xed, 0xfe, 1}
	}
	if !validBinary(valid) {
		t.Fatal("valid platform binary should be accepted")
	}
	if validBinary([]byte("not a binary")) {
		t.Fatal("invalid binary should be rejected")
	}
}

func TestPlatformAssetNames(t *testing.T) {
	if name := platformAsset(); name == "" || name[:9] != "6project-" {
		t.Fatalf("unexpected platform asset: %q", name)
	}
}
