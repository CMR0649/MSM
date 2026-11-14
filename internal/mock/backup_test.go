package mock

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupAndRestore(t *testing.T) {
	root := t.TempDir()
	data := `{"servers":[{"id":"abc","name":"test","status":"stopped","core":"Paper","version":"1.20.6","port":25565,"javaPath":"/java/bin/java"}]}`
	if err := os.WriteFile(filepath.Join(root, "servers.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	world := filepath.Join(root, "abc", "world")
	if err := os.MkdirAll(world, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(world, "level.dat"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "abc", "server.properties"), []byte("level-name=world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := s.CreateBackup("abc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(info.Name, "world-") || !strings.HasSuffix(info.Name, ".zip") {
		t.Fatalf("backup name = %q", info.Name)
	}
	if info, err := os.Stat(filepath.Join(root, "abc", "backup", info.Name)); err != nil || info.Size() == 0 {
		t.Fatal("backup zip missing")
	}
	if err := os.WriteFile(filepath.Join(world, "level.dat"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.RestoreBackup("abc", info.Name); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(world, "level.dat"))
	if err != nil || string(got) != "old" {
		t.Fatalf("restored level = %q, %v", got, err)
	}
	backupWorld, err := os.ReadFile(filepath.Join(root, "abc", "world-backup", "level.dat"))
	if err != nil || string(backupWorld) != "new" {
		t.Fatalf("backup world = %q, %v", backupWorld, err)
	}
	// A second restore must remove the existing world-backup folder first.
	if err := os.WriteFile(filepath.Join(world, "level.dat"), []byte("newer"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.RestoreBackup("abc", info.Name); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(filepath.Join(root, "abc", "world-backup", "level.dat"))
	if string(got) != "newer" {
		t.Fatalf("world-backup was not replaced: %q", got)
	}
	if err := s.DeleteBackup("abc", info.Name); err != nil {
		t.Fatal(err)
	}
	if backups, _ := s.Backups("abc"); len(backups) != 0 {
		t.Fatalf("backups after delete = %+v", backups)
	}
}

func TestImportZip(t *testing.T) {
	root := t.TempDir()
	zipPath := filepath.Join(root, "server.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("server.properties")
	_, _ = w.Write([]byte("server-port=25565\n"))
	w, _ = zw.Create("msm-server.json")
	_, _ = w.Write([]byte(`{"name":"Imported","version":"1.20.6"}`))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	srv, err := s.ImportZip(zipPath, ImportMeta{Name: "Imported", Version: "1.20.6", JavaPath: "/java/bin/java"})
	if err != nil {
		t.Fatal(err)
	}
	if srv.Name != "Imported" || srv.Version != "1.20.6" {
		t.Fatalf("server = %+v", srv)
	}
	if _, err := os.Stat(filepath.Join(root, srv.ID, "server.properties")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, srv.ID, "msm-server.json")); !os.IsNotExist(err) {
		t.Fatal("manifest should not be extracted")
	}
}
