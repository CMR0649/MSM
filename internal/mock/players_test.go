package mock

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnlinePlayersFromConsole(t *testing.T) {
	root := t.TempDir()
	data := `{"servers":[{"id":"abc","name":"test","status":"stopped","core":"Paper","version":"1.20.6","port":25565,"javaPath":"/java/bin/java"}]}`
	if err := os.WriteFile(filepath.Join(root, "servers.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "abc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "usercache.json"), []byte(`[{"name":"Steve","uuid":"11111111-1111-1111-1111-111111111111"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	s.handleLine("abc", "[12:00:00] [Server thread/INFO]: Steve joined the game")
	players, err := s.Players("abc")
	if err != nil || len(players) != 1 || !players[0].Online {
		t.Fatalf("players = %+v, %v", players, err)
	}
	if err := s.PlayerAction("abc", "Steve", "op", ""); err != nil {
		t.Fatal(err)
	}
	players, _ = s.Players("abc")
	if len(players) != 1 || !players[0].Op {
		t.Fatalf("op players = %+v", players)
	}
	s.handleLine("abc", "[12:00:05] [Server thread/INFO]: Steve left the game")
	players, _ = s.Players("abc")
	if len(players) != 1 || players[0].Online {
		t.Fatalf("offline players = %+v", players)
	}
}
