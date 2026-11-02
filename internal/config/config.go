// Package config loads rig's user configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// DefaultAdapter is used when the config does not name one.
const DefaultAdapter = "echo"

// Config is what lives in ~/.config/rig/config.toml.
type Config struct {
	Adapter     string         `toml:"adapter"`
	Model       string         `toml:"model"`
	System      string         `toml:"system_prompt"`
	Permissions Permissions    `toml:"permissions"`
	UI          UI             `toml:"ui"`
	Adapters    map[string]any `toml:"adapters"`

	// Path is where the config was loaded from, or would be written to.
	Path string `toml:"-"`
	// Missing is true when the file did not exist and defaults were used.
	Missing bool `toml:"-"`
}

type Permissions struct {
	Mode  string   `toml:"mode"`
	Allow []string `toml:"allow"`
	Deny  []string `toml:"deny"`
}

type UI struct {
	Theme       string `toml:"theme"`
	Mouse       bool   `toml:"mouse"`
	Transparent bool   `toml:"transparent"`
}

// Default returns the configuration used when nothing is on disk.
func Default() Config {
	return Config{
		Adapter: DefaultAdapter,
		Permissions: Permissions{
			Mode: "ask",
			Deny: []string{"aws:iam:*Delete*", "aws:organizations:*"},
		},
		UI: UI{Theme: "auto"},
	}
}

// Path resolves the config file location.
func Path() (string, error) {
	if p := os.Getenv("RIG_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rig", "config.toml"), nil
}

// Load reads the config, falling back to defaults when the file is absent.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	cfg := Default()
	cfg.Path = path

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg.Missing = true
		return cfg, nil
	}
	if err != nil {
		return Config{}, err
	}

	var file Config
	if _, err := toml.Decode(string(data), &file); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	merge(&cfg, file)
	cfg.Path = path
	return cfg, nil
}

// merge overlays a decoded file on top of defaults without erasing unset fields.
func merge(dst *Config, src Config) {
	if src.Adapter != "" {
		dst.Adapter = src.Adapter
	}
	if src.Model != "" {
		dst.Model = src.Model
	}
	if src.System != "" {
		dst.System = src.System
	}
	if src.Permissions.Mode != "" {
		dst.Permissions.Mode = src.Permissions.Mode
	}
	if src.Permissions.Allow != nil {
		dst.Permissions.Allow = src.Permissions.Allow
	}
	if src.Permissions.Deny != nil {
		dst.Permissions.Deny = src.Permissions.Deny
	}
	if src.UI.Theme != "" {
		dst.UI.Theme = src.UI.Theme
	}
	dst.UI.Mouse = src.UI.Mouse || dst.UI.Mouse
	if src.Adapters != nil {
		dst.Adapters = src.Adapters
	}
}

// Template is a commented starter config written by `rig init`.
func Template() string {
	return strings.TrimLeft(`
# rig configuration
adapter = "echo"
model   = ""

[permissions]
# read-only | ask | allow
mode = "ask"
allow = []
deny  = ["aws:iam:*Delete*", "aws:organizations:*"]

[ui]
theme = "auto"

# Adapter-specific settings live under [adapters.<name>].
# [adapters.claude]
# command = "claude"
`, "\n")
}
