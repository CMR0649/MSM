package mock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModsAndFileManagement(t *testing.T) {
	root := t.TempDir()
	data := `{"servers":[{"id":"abc","name":"test","status":"stopped","core":"Paper","version":"1.20.6","port":25565,"javaPath":"/java/bin/java"}]}`
	if err := os.WriteFile(filepath.Join(root, "servers.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	modsDir := filepath.Join(root, "abc", "mods")
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveMod("abc", "example.jar", strings.NewReader("mod")); err != nil {
		t.Fatal(err)
	}
	mods, err := s.Mods("abc")
	if err != nil || len(mods) != 1 || !mods[0].Enabled || mods[0].Name != "example" {
		t.Fatalf("mods = %+v, %v", mods, err)
	}
	if err := s.ToggleMod("abc", "example.jar"); err != nil {
		t.Fatal(err)
	}
	mods, _ = s.Mods("abc")
	if len(mods) != 1 || mods[0].Enabled || mods[0].File != "example.jar.disabled" {
		t.Fatalf("disabled mods = %+v", mods)
	}
	if err := s.DeleteMod("abc", "example.jar.disabled"); err != nil {
		t.Fatal(err)
	}
	if mods, _ = s.Mods("abc"); len(mods) != 0 {
		t.Fatalf("mods after delete = %+v", mods)
	}

	if err := s.SaveFile("abc", "config", "test.yml", strings.NewReader("a: b")); err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePath("abc", "newdir", true); err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePath("abc", "newdir/empty.txt", false); err != nil {
		t.Fatal(err)
	}
	if err := s.DeletePath("abc", "newdir"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "abc", "newdir")); !os.IsNotExist(err) {
		t.Fatal("directory should be deleted")
	}
}
