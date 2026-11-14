package mock

import (
	"encoding/json"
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

func TestPersistedServerOnlyDurableFields(t *testing.T) {
	root := t.TempDir()
	data := `{"servers":[{"id":"abc","name":"test","status":"running","core":"Paper","coreVersion":"151","version":"1.20.6","address":"0.0.0.0","port":25570,"playersMax":50,"directory":"old","motd":"old","memoryLimitMB":4096,"javaPath":"/java/bin/java","javaVersion":"21","launcher":"server.jar","createdAt":123}]}`
	if err := os.WriteFile(filepath.Join(root, "servers.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "abc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "server.properties"), []byte("server-port=25580\nmotd=hello\nmax-players=30\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	s.mu.Lock()
	s.saveLocked()
	s.mu.Unlock()
	b, err := os.ReadFile(filepath.Join(root, "servers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	servers := raw["servers"].([]any)
	entry := servers[0].(map[string]any)
	for _, key := range []string{"status", "address", "port", "playersMax", "directory", "motd", "createdAt", "cpu", "playersOnline"} {
		if _, ok := entry[key]; ok {
			t.Fatalf("persisted field %q should be removed: %s", key, b)
		}
	}
	list := s.List()
	if list[0].Port != 25580 || list[0].Motd != "hello" || list[0].PlayersMax != 30 {
		t.Fatalf("loaded properties = %+v", list[0])
	}
}
