package api

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	t.Setenv("HTH_CONFIG", path)

	want := Config{Server: "https://example.test", Team: "team-07", Secret: "s3cret"}
	if err := SaveConfig(want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
		}
	}
}

func TestLoadConfigMissingFileGivesDefaultServer(t *testing.T) {
	t.Setenv("HTH_CONFIG", filepath.Join(t.TempDir(), "none.json"))
	got, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.Server != DefaultServer || got.Team != "" || got.Secret != "" {
		t.Fatalf("got %+v", got)
	}
}

func TestLoadConfigNamesTheFileWhenItIsCorrupt(t *testing.T) {
	for _, body := range []string{"", "{"} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("HTH_CONFIG", path)
		_, err := LoadConfig()
		if !errors.Is(err, ErrCorruptConfig) || !strings.Contains(err.Error(), path) {
			t.Errorf("body %q: err = %v, want ErrCorruptConfig naming %s", body, err, path)
		}
	}
}

func TestConfigSitsBesideTheExecutable(t *testing.T) {
	t.Setenv("HTH_CONFIG", "")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	got, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(filepath.Dir(exe), "hth-config.json"); got != want {
		t.Fatalf("config path %q, want %q", got, want)
	}
}
