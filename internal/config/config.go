// Package config reads and writes ~/.config/bb/{config,hosts}.yml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const Host = "bitbucket.org"

// defaultWorkspaceKey is kept per account when logged in, else in config.yml.
const defaultWorkspaceKey = "default_workspace"

// Option is a config.yml key that `bb config` knows about.
type Option struct {
	Key          string
	Description  string
	DefaultValue string
	Allowed      []string
}

var Options = []Option{
	{Key: "git_protocol", Description: "the protocol to use for git clone and push operations", DefaultValue: "https", Allowed: []string{"https", "ssh"}},
	{Key: "editor", Description: "the text editor program to use for authoring text"},
	{Key: "prompt", Description: "toggle interactive prompting in the terminal", DefaultValue: "enabled", Allowed: []string{"enabled", "disabled"}},
	{Key: "pager", Description: "the terminal pager program to send standard output to"},
	{Key: "browser", Description: "the web browser to use for opening URLs"},
	{Key: defaultWorkspaceKey, Description: "the workspace used when a repository or workspace is not otherwise specified, kept for each account"},
}

type Config struct {
	dir     string
	values  map[string]string
	hosts   map[string]*hostEntry
	keyring Keyring
}

// Dir returns BB_CONFIG_DIR, else $XDG_CONFIG_HOME/bb, else ~/.config/bb.
func Dir() string {
	if d := os.Getenv("BB_CONFIG_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "bb")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "bb")
}

// Load reads config from dir; missing files are treated as empty.
func Load(dir string, kr Keyring) (*Config, error) {
	c := &Config{dir: dir, values: map[string]string{}, hosts: map[string]*hostEntry{}, keyring: kr}
	if err := readYAML(filepath.Join(dir, "config.yml"), &c.values); err != nil {
		return nil, err
	}
	if err := readYAML(filepath.Join(dir, "hosts.yml"), &c.hosts); err != nil {
		return nil, err
	}
	c.upgrade()
	return c, nil
}

func readYAML(path string, v any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(b, v); err != nil {
		return fmt.Errorf("invalid config file %s: %w", path, err)
	}
	return nil
}

func (c *Config) Dir() string       { return c.dir }
func (c *Config) HostsPath() string { return filepath.Join(c.dir, "hosts.yml") }

// Get returns the value for key, falling back to its default.
func (c *Config) Get(key string) string {
	if key == defaultWorkspaceKey {
		if v := os.Getenv("BB_WORKSPACE"); v != "" {
			return v
		}
		if a := c.active(); a != nil {
			return a.DefaultWorkspace
		}
	}
	if v, ok := c.values[key]; ok && v != "" {
		return v
	}
	for _, o := range Options {
		if o.Key == key {
			return o.DefaultValue
		}
	}
	return ""
}

// Set validates and stores key; call Write to persist.
func (c *Config) Set(key, value string) error {
	i := slices.IndexFunc(Options, func(o Option) bool { return o.Key == key })
	if i < 0 {
		return &UnknownKeyError{Key: key}
	}
	if allowed := Options[i].Allowed; len(allowed) > 0 && !slices.Contains(allowed, value) {
		return &InvalidValueError{Key: key, Value: value, Allowed: allowed}
	}
	if a := c.active(); a != nil && key == defaultWorkspaceKey {
		a.DefaultWorkspace = value
		return nil
	}
	c.values[key] = value
	return nil
}

func (c *Config) Write() error {
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return err
	}
	if err := writeYAML(filepath.Join(c.dir, "config.yml"), c.values, 0o600); err != nil {
		return err
	}
	return writeYAML(c.HostsPath(), c.hosts, 0o600)
}

func writeYAML(path string, v any, mode os.FileMode) error {
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, mode)
}

type UnknownKeyError struct{ Key string }

func (e *UnknownKeyError) Error() string {
	keys := make([]string, len(Options))
	for i, o := range Options {
		keys[i] = o.Key
	}
	return fmt.Sprintf("unknown config key %q; known keys: %s", e.Key, strings.Join(keys, ", "))
}

// Known reports whether key is a config.yml option.
func Known(key string) bool {
	return slices.ContainsFunc(Options, func(o Option) bool { return o.Key == key })
}

type InvalidValueError struct {
	Key, Value string
	Allowed    []string
}

func (e *InvalidValueError) Error() string {
	return fmt.Sprintf("failed to set %q to %q: valid values are '%s'", e.Key, e.Value, strings.Join(e.Allowed, "', '"))
}
