package java

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/CMR0649/MSM/internal/config"
)

func writeManaged(t *testing.T, root, name, version string) string {
	t.Helper()
	home := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "bin", "java"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "bin", "javac"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	release := "JAVA_VERSION=\"" + version + "\"\nIMPLEMENTOR=\"Zulu\"\nOS_ARCH=\"x86_64\"\n"
	if err := os.WriteFile(filepath.Join(home, "release"), []byte(release), 0o644); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestScanManaged(t *testing.T) {
	root := t.TempDir()
	home := writeManaged(t, root, "J21", "21.0.13")
	got := scanManaged(root)
	if len(got) != 1 {
		t.Fatalf("got %d runtimes", len(got))
	}
	rt := got[0]
	if rt.Major != 21 || rt.Version != "21.0.13" || rt.Kind != "JDK" || !rt.Managed || rt.Home != home {
		t.Fatalf("unexpected runtime: %+v", rt)
	}
}

func TestDisabledAndDelete(t *testing.T) {
	root := t.TempDir()
	writeManaged(t, root, "J21", "21.0.13")
	cfgPath := filepath.Join(t.TempDir(), "MSM.conf")
	cfg := config.Default()
	m := NewManager(cfg, cfgPath, root)
	m.runtimes = scanManaged(root)
	m.scanned = true
	id := m.runtimes[0].ID
	if err := m.SetDisabled(id, true); err != nil {
		t.Fatal(err)
	}
	if !m.runtimes[0].Disabled {
		t.Fatal("runtime should be disabled")
	}
	if len(cfg.Java.Disabled) != 1 || cfg.Java.Disabled[0] != id {
		t.Fatalf("disabled config = %v", cfg.Java.Disabled)
	}
	if err := m.SetDisabled(id, false); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Java.Disabled) != 0 {
		t.Fatalf("disabled config should be empty")
	}
	if err := m.Delete(id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "J21")); !os.IsNotExist(err) {
		t.Fatalf("managed runtime should be deleted")
	}
}

func TestDeleteSystemRefused(t *testing.T) {
	m := NewManager(config.Default(), filepath.Join(t.TempDir(), "MSM.conf"), t.TempDir())
	m.runtimes = []Runtime{{ID: "system:x", Home: "/usr/lib/jvm/test", Managed: false}}
	m.scanned = true
	if err := m.Delete("system:x"); err == nil {
		t.Fatal("expected system deletion to fail")
	}
}

func TestExtractTarGzAndFindHome(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "zulu.tar.gz")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	add := func(name, body string, mode int64) {
		t.Helper()
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("zulu-test/bin/java", "#!/bin/sh\n", 0o755)
	add("zulu-test/release", "JAVA_VERSION=\"21.0.13\"\n", 0o644)
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	if err := extractArchive(archive, dest, "tar.gz"); err != nil {
		t.Fatal(err)
	}
	home, err := findJavaHome(dest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "bin", "java")); err != nil {
		t.Fatal(err)
	}
}

func TestSafeJoinRejectsTraversal(t *testing.T) {
	if _, err := safeJoin(t.TempDir(), "../escape"); err == nil {
		t.Fatal("expected traversal error")
	}
}

func TestRecommendUsesManagedFirst(t *testing.T) {
	root := t.TempDir()
	writeManaged(t, root, "J21", "21.0.13")
	m := NewManager(config.Default(), filepath.Join(t.TempDir(), "MSM.conf"), root)
	m.runtimes = append(scanManaged(root), Runtime{
		ID: "system:test", Kind: "JDK", Version: "21.0.12", Major: 21, Path: "/usr/bin/java", Home: "/usr/lib/jvm/test", Source: SourceSystem,
	})
	m.scanned = true
	rt, err := m.Resolve(21)
	if err != nil {
		t.Fatal(err)
	}
	if !rt.Managed {
		t.Fatalf("expected managed runtime, got %+v", rt)
	}
	rec, err := m.Recommend(context.Background(), "1.21.4")
	if err != nil || rec.RequiredMajor != 21 || rec.Runtime == nil || !rec.Runtime.Managed {
		t.Fatalf("recommend = %+v, err %v", rec, err)
	}
}

func TestExtractZip(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "zulu.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	entries := []struct {
		name string
		body string
		mode os.FileMode
	}{
		{"zulu-test/bin/java.exe", "x", 0o755},
		{"zulu-test/release", "JAVA_VERSION=\"21.0.13\"\n", 0o644},
	}
	for _, entry := range entries {
		hdr := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		hdr.SetMode(entry.mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	if err := extractArchive(archive, dest, "zip"); err != nil {
		t.Fatal(err)
	}
	home, err := findJavaHome(dest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "bin", "java.exe")); err != nil {
		t.Fatal(err)
	}
}
