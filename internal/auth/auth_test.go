package auth

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/pquerna/otp/totp"
)

func TestPasswordHash(t *testing.T) {
	hash, err := hashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword(hash, "correct horse battery") {
		t.Fatal("valid password rejected")
	}
	if verifyPassword(hash, "wrong password") {
		t.Fatal("invalid password accepted")
	}
	if verifyPassword("", "anything") {
		t.Fatal("empty hash accepted")
	}
}

func TestTOTPCode(t *testing.T) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "MSM", AccountName: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	code, err := totp.GenerateCode(key.Secret(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !validateTOTPCode(key.Secret(), code) {
		t.Fatal("valid TOTP code rejected")
	}
	if validateTOTPCode(key.Secret(), "000000") {
		t.Fatal("invalid TOTP code accepted")
	}
}

func TestSetupPersistsMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := config.Default()
	m := NewManager(cfg, path)
	if err := m.Setup(config.ModeNone, "", ""); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Auth.Mode != config.ModeNone {
		t.Fatalf("mode = %q", loaded.Auth.Mode)
	}
	if err := m.Setup(config.ModePassword, "another password", ""); err == nil {
		t.Fatal("second setup should fail")
	}
}

func TestClearSessionsKeepsLocal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	m := NewManager(config.Default(), path)
	local := m.CreateSession(true)
	remote := m.CreateSession(false)
	m.ClearSessions()
	if _, ok := m.sessions[local]; !ok {
		t.Fatal("local session was cleared")
	}
	if _, ok := m.sessions[remote]; ok {
		t.Fatal("remote session was kept")
	}
}

func TestConfigureKeepsLocalSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	m := NewManager(config.Default(), path)
	if err := m.Setup(config.ModePassword, "password123", ""); err != nil {
		t.Fatal(err)
	}
	local := m.CreateSession(true)
	remote := m.CreateSession(false)
	if err := m.Configure(config.ModePassword, "password123", "", "newpassword123", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.sessions[local]; !ok {
		t.Fatal("local session was cleared by Configure")
	}
	if _, ok := m.sessions[remote]; ok {
		t.Fatal("remote session survived Configure")
	}
}

func TestShortPasswordAllowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	m := NewManager(config.Default(), path)
	if err := m.Setup(config.ModePassword, "", ""); err == nil {
		t.Fatal("empty password should be rejected")
	}
	m = NewManager(config.Default(), path)
	if err := m.Setup(config.ModePassword, "123", ""); err != nil {
		t.Fatalf("short password rejected: %v", err)
	}
	if !m.VerifyLogin("123", "") {
		t.Fatal("short password did not authenticate")
	}
}
