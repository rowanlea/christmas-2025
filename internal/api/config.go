package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const DefaultServer = "https://lscc.lifeatcodurance.com/"

// ErrCorruptConfig marks a config file that exists but does not hold valid JSON.
var ErrCorruptConfig = errors.New("config file is not valid JSON; run hth login <team> to replace it")

type Config struct {
	Server string `json:"server"`
	Team   string `json:"team"`
	Secret string `json:"secret"`
}

// ExecutableDir is the folder holding the running hth binary, with symlinks
// resolved. The config and the outputs folder live there, so everything hth
// writes stays in the team's copy of the repo.
func ExecutableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Dir(exe), nil
}

// configPath is hth-config.json beside the binary, unless HTH_CONFIG names
// another file.
func configPath() (string, error) {
	if p := os.Getenv("HTH_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := ExecutableDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hth-config.json"), nil
}

// LoadConfig reads the saved config. A missing file yields an empty config
// with the default server.
func LoadConfig() (Config, error) {
	cfg := Config{Server: DefaultServer}
	path, err := configPath()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{Server: DefaultServer}, fmt.Errorf("%s: %w (%v)", path, ErrCorruptConfig, err)
	}
	if cfg.Server == "" {
		cfg.Server = DefaultServer
	}
	return cfg, nil
}

// SaveConfig writes cfg to a temporary file beside the config and renames it
// into place, so an interrupted save never leaves a truncated config.
func SaveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	return nil
}
