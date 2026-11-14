package mock

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/Tnze/go-mc/nbt"
)

func TestLevelDatSeedAndRules(t *testing.T) {
	dir := t.TempDir()
	worldDir := filepath.Join(dir, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := map[string]any{
		"Data": map[string]any{
			"RandomSeed": int64(123456789),
			"GameRules": map[string]any{
				"doDaylightCycle": "true",
				"keepInventory":   "false",
			},
		},
	}
	raw, err := nbt.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(worldDir, "level.dat")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	_, _ = gz.Write(raw)
	_ = gz.Close()
	_ = f.Close()

	s := NewStore(dir)
	// Register a stopped server whose directory is dir/world's parent.
	s.servers["s1"] = &Server{ID: "s1", Status: StatusStopped}
	s.order = append(s.order, "s1")
	// NewStore roots servers at dir/s1; use the actual layout.
	if err := os.MkdirAll(filepath.Join(dir, "s1", "world"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, filepath.Join(dir, "s1", "world", "level.dat")); err != nil {
		t.Fatal(err)
	}
	w, err := s.World("s1")
	if err != nil {
		t.Fatal(err)
	}
	if !w.Generated || w.Seed != "123456789" || w.Rules["doDaylightCycle"] != "true" {
		t.Fatalf("world = %+v", w)
	}
	if _, err := s.UpdateWorldRules("s1", map[string]bool{"doDaylightCycle": false}); err != nil {
		t.Fatal(err)
	}
	w, _ = s.World("s1")
	if w.Rules["doDaylightCycle"] != "false" {
		t.Fatalf("rules = %+v", w.Rules)
	}
}
