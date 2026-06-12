package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Widget struct {
	Enabled  bool          `koanf:"enabled"`
	Interval time.Duration `koanf:"interval"`
}

type Config struct {
	Widgets map[string]Widget `koanf:"widgets"`
}

func defaults() map[string]interface{} {
	return map[string]interface{}{
		"widgets.cpu.enabled":    true,
		"widgets.cpu.interval":   "1s",
		"widgets.mem.enabled":    true,
		"widgets.mem.interval":   "2s",
		"widgets.disk.enabled":   true,
		"widgets.disk.interval":  "10s",
		"widgets.net.enabled":    true,
		"widgets.net.interval":   "1s",
		"widgets.procs.enabled":  true,
		"widgets.procs.interval": "3s",
	}
}

// Path returns the config file location: ~/.config/go-tui/config.toml.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "go-tui", "config.toml"), nil
}

// Load reads the config file, falling back to defaults if it is missing.
func Load() (Config, error) {
	k := koanf.New(".")
	if err := k.Load(confmap.Provider(defaults(), "."), nil); err != nil {
		return Config{}, err
	}

	path, err := Path()
	if err == nil {
		if err := k.Load(file.Provider(path), toml.Parser()); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			return Config{}, err
		}
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Widget returns the config for a named widget, with safe fallbacks.
func (c Config) Widget(name string) Widget {
	w, ok := c.Widgets[name]
	if !ok {
		return Widget{Enabled: false, Interval: 5 * time.Second}
	}
	if w.Interval <= 0 {
		w.Interval = time.Second
	}
	return w
}
