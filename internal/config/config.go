package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	ModeUnset    = ""
	ModeNone     = "none"
	ModePassword = "password"
	ModeTOTP     = "totp"
)

type TLS struct {
	CertFile string `json:"certFile,omitempty"`
	KeyFile  string `json:"keyFile,omitempty"`
}

type Web struct {
	Enabled bool   `json:"enabled"`
	Listen  string `json:"listen"`
	Port    int    `json:"port"`
	TLS     TLS    `json:"tls"`
}

type Auth struct {
	Mode         string `json:"mode"`
	PasswordHash string `json:"passwordHash,omitempty"`
	TOTPSecret   string `json:"totpSecret,omitempty"`
}

type Java struct {
	Disabled []string `json:"disabled,omitempty"`
	Manual   []string `json:"manual,omitempty"`
}

type Config struct {
	Web            Web    `json:"web"`
	Auth           Auth   `json:"auth"`
	Java           Java   `json:"java"`
	DownloadSource string `json:"downloadSource,omitempty"`
	Proxy          Proxy  `json:"proxy"`
}

func Default() *Config {
	return &Config{
		Web: Web{
			Enabled: false,
			Listen:  "0.0.0.0",
			Port:    25580,
		},
		DownloadSource: "official",
		Proxy:          Proxy{Type: "http", Port: 80},
	}
}

// Home returns the directory containing the MSM executable. MSM is portable:
// configuration and downloaded Java runtimes live next to the binary.
func Home() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe), nil
}

func DefaultPath() (string, error) {
	dir, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "MSM.conf"), nil
}

func Load(path string) (*Config, error) {
	cfg := Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Web.Listen == "" {
		cfg.Web.Listen = "0.0.0.0"
	}
	if cfg.Web.Port == 0 {
		cfg.Web.Port = 25580
	}
	if cfg.DownloadSource == "" {
		cfg.DownloadSource = "official"
	}
	if cfg.Proxy.Type == "" {
		cfg.Proxy.Type = "http"
	}
	if cfg.Proxy.Port == 0 {
		cfg.Proxy.Port = 80
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	switch c.Auth.Mode {
	case ModeUnset, ModeNone, ModePassword, ModeTOTP:
	default:
		return fmt.Errorf("unknown auth mode %q", c.Auth.Mode)
	}
	if c.Web.Port < 1 || c.Web.Port > 65535 {
		return fmt.Errorf("invalid web port %d", c.Web.Port)
	}
	switch c.DownloadSource {
	case "", "official", "bmcl":
	default:
		return fmt.Errorf("unknown download source %q", c.DownloadSource)
	}
	if err := c.Proxy.Validate(); err != nil {
		return err
	}
	return nil
}

func (c *Config) Save(path string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
