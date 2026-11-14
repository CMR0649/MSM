package mock

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPersistedServersStopped(t *testing.T) {
	root := t.TempDir()
	data := `{"servers":[{"id":"abc","name":"test","status":"running","core":"Paper","version":"1.20.6","port":25565,"javaPath":"/java/bin/java"}]}`
	if err := os.WriteFile(filepath.Join(root, "servers.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	list := s.List()
	if len(list) != 1 || list[0].Status != StatusStopped || list[0].Name != "test" {
		t.Fatalf("list = %+v", list)
	}
	if err := s.Command("abc", "list"); err == nil {
		t.Fatal("command on stopped server should fail")
	}
}

func TestPowerUnknownServer(t *testing.T) {
	s := NewStore(t.TempDir())
	if _, err := s.Power("missing", "start"); err == nil {
		t.Fatal("expected error")
	}
}
