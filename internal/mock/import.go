package mock

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ImportMeta struct {
	Name        string `json:"name"`
	Core        string `json:"core"`
	CoreVersion string `json:"coreVersion"`
	Version     string `json:"version"`
	Port        int    `json:"port"`
	MemoryMB    int    `json:"memoryMB"`
	Motd        string `json:"motd"`
	JavaPath    string `json:"javaPath"`
	JavaVersion string `json:"javaVersion"`
	Launcher    string `json:"launcher"`
	AcceptEULA  bool   `json:"acceptEula"`
}

func (s *Store) ImportZip(zipPath string, meta ImportMeta) (Server, error) {
	if strings.TrimSpace(meta.Name) == "" {
		meta.Name = "导入的服务器"
	}
	if meta.Port == 0 {
		meta.Port = 25565
	}
	if meta.Port < 1 || meta.Port > 65535 {
		return Server{}, fmt.Errorf("invalid port")
	}
	if meta.MemoryMB == 0 {
		meta.MemoryMB = 2048
	}
	if meta.MemoryMB < 512 {
		return Server{}, fmt.Errorf("memory must be at least 512 MB")
	}
	if meta.Version == "" {
		return Server{}, fmt.Errorf("minecraft version is required")
	}
	if meta.JavaPath == "" {
		return Server{}, fmt.Errorf("java runtime is required")
	}
	id := randomID()
	dir := filepath.Join(s.root, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Server{}, err
	}
	if err := extractZip(zipPath, dir); err != nil {
		_ = os.RemoveAll(dir)
		return Server{}, err
	}
	if meta.Launcher == "" {
		meta.Launcher = detectLauncher(dir)
	}
	if meta.AcceptEULA {
		_ = os.WriteFile(filepath.Join(dir, "eula.txt"), []byte("eula=true\n"), 0o644)
	}
	srv := Server{
		ID:            id,
		Name:          strings.TrimSpace(meta.Name),
		Status:        StatusStopped,
		Core:          meta.Core,
		CoreVersion:   meta.CoreVersion,
		Version:       meta.Version,
		Address:       localAddress(),
		Port:          meta.Port,
		PlayersMax:    20,
		MemoryLimitMB: meta.MemoryMB,
		Directory:     "servers/" + id,
		Motd:          meta.Motd,
		JavaPath:      meta.JavaPath,
		JavaVersion:   meta.JavaVersion,
		Launcher:      meta.Launcher,
		CreatedAt:     time.Now().Unix(),
	}
	if srv.Motd == "" {
		srv.Motd = srv.Name
	}
	s.mu.Lock()
	s.add(srv)
	s.saveLocked()
	s.mu.Unlock()
	s.emit(Event{Type: "created", Data: srv})
	return srv, nil
}

func extractZip(zipPath, dest string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("读取压缩包失败: %w", err)
	}
	defer reader.Close()
	root, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	for _, entry := range reader.File {
		name := filepath.Clean(strings.TrimPrefix(entry.Name, "/"))
		if name == "." || name == "msm-server.json" {
			continue
		}
		target := filepath.Join(root, filepath.FromSlash(name))
		check, err := filepath.Rel(root, target)
		if err != nil || check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) || filepath.IsAbs(check) {
			return fmt.Errorf("压缩包包含非法路径")
		}
		if entry.FileInfo().Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("压缩包包含符号链接")
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := entry.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, entry.Mode().Perm())
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func detectLauncher(dir string) string {
	for _, name := range []string{"run.sh", "run.bat"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return name
		}
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "forge-*.jar"))
	for _, match := range matches {
		base := filepath.Base(match)
		if !strings.HasSuffix(base, "-installer.jar") {
			return base
		}
	}
	matches, _ = filepath.Glob(filepath.Join(dir, "minecraft_server*.jar"))
	if len(matches) > 0 {
		return filepath.Base(matches[len(matches)-1])
	}
	if _, err := os.Stat(filepath.Join(dir, "server.jar")); err == nil {
		return "server.jar"
	}
	return ""
}
