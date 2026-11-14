package config

import (
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.Web.Enabled = true
	cfg.Web.Listen = "0.0.0.0"
	cfg.Web.Port = 25581
	cfg.Auth.Mode = ModeNone
	cfg.Java.Disabled = []string{"managed:test"}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Web.Port != 25581 || loaded.Web.Listen != "0.0.0.0" || loaded.Auth.Mode != ModeNone {
		t.Fatalf("unexpected config: %+v", loaded)
	}
	if len(loaded.Java.Disabled) != 1 || loaded.Java.Disabled[0] != "managed:test" {
		t.Fatalf("unexpected disabled java: %+v", loaded.Java.Disabled)
	}
}

func TestValidatePort(t *testing.T) {
	cfg := Default()
	cfg.Web.Port = 70000
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid port error")
	}
	cfg.Web.Port = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected zero port error")
	}
}

func TestDownloadSourceValidation(t *testing.T) {
	cfg := Default()
	if cfg.DownloadSource != "official" {
		t.Fatalf("default source = %q", cfg.DownloadSource)
	}
	cfg.DownloadSource = "bmcl"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.DownloadSource = "invalid"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid source error")
	}
}
