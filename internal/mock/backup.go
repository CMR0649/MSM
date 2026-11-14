package mock

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
	World   string `json:"world"`
}

func (s *Store) levelName(dir string) string {
	props, err := readProperties(filepath.Join(dir, "server.properties"))
	if err == nil {
		if name := strings.TrimSpace(props["level-name"]); name != "" && filepath.Base(name) == name {
			return name
		}
	}
	return "world"
}

func (s *Store) backupDir(id string) (string, string, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return "", "", fmt.Errorf("server not found")
	}
	if srv.Status != StatusStopped {
		s.mu.Unlock()
		return "", "", fmt.Errorf("请先停止服务器")
	}
	dir := filepath.Join(s.root, srv.ID)
	s.mu.Unlock()
	return dir, s.levelName(dir), nil
}

func (s *Store) Backups(id string) ([]BackupInfo, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server not found")
	}
	dir := filepath.Join(s.root, srv.ID)
	s.mu.Unlock()
	world := s.levelName(dir)
	backupDir := filepath.Join(dir, "backup")
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupInfo{}, nil
		}
		return nil, err
	}
	out := make([]BackupInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupInfo{Name: entry.Name(), Size: info.Size(), ModTime: info.ModTime().Unix(), World: world})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ModTime > out[j].ModTime })
	return out, nil
}

func (s *Store) CreateBackup(id string) (BackupInfo, error) {
	dir, world, err := s.backupDir(id)
	if err != nil {
		return BackupInfo{}, err
	}
	worldDir := filepath.Join(dir, world)
	info, err := os.Stat(worldDir)
	if err != nil || !info.IsDir() {
		return BackupInfo{}, fmt.Errorf("存档文件夹不存在")
	}
	backupDir := filepath.Join(dir, "backup")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return BackupInfo{}, err
	}
	name := world + "-" + time.Now().Format("060102-150405") + ".zip"
	target := filepath.Join(backupDir, name)
	for i := 1; ; i++ {
		if _, err := os.Stat(target); os.IsNotExist(err) {
			break
		}
		name = fmt.Sprintf("%s-%s-%d.zip", world, time.Now().Format("060102-150405"), i)
		target = filepath.Join(backupDir, name)
	}
	if err := zipDir(worldDir, target); err != nil {
		_ = os.Remove(target)
		return BackupInfo{}, err
	}
	info, err = os.Stat(target)
	if err != nil {
		return BackupInfo{}, err
	}
	return BackupInfo{Name: name, Size: info.Size(), ModTime: info.ModTime().Unix(), World: world}, nil
}

func (s *Store) RestoreBackup(id, name string) error {
	dir, world, err := s.backupDir(id)
	if err != nil {
		return err
	}
	if name == "" || filepath.Base(name) != name || !strings.HasSuffix(strings.ToLower(name), ".zip") {
		return fmt.Errorf("无效的备份文件")
	}
	backupPath := filepath.Join(dir, "backup", name)
	info, err := os.Stat(backupPath)
	if err != nil || info.IsDir() {
		return fmt.Errorf("备份文件不存在")
	}
	worldDir := filepath.Join(dir, world)
	backupWorld := worldDir + "-backup"
	if _, err := os.Stat(backupWorld); err == nil {
		if err := os.RemoveAll(backupWorld); err != nil {
			return err
		}
	}
	hadWorld := false
	if _, err := os.Stat(worldDir); err == nil {
		if err := os.Rename(worldDir, backupWorld); err != nil {
			return err
		}
		hadWorld = true
	}
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		if hadWorld {
			_ = os.Rename(backupWorld, worldDir)
		}
		return err
	}
	if err := extractZip(backupPath, worldDir); err != nil {
		_ = os.RemoveAll(worldDir)
		if hadWorld {
			_ = os.Rename(backupWorld, worldDir)
		}
		return err
	}
	return nil
}

func zipDir(src, dest string) error {
	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer file.Close()
	zw := zip.NewWriter(file)
	err = filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == src {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(writer, in)
		in.Close()
		return copyErr
	})
	if err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

func (s *Store) DeleteBackup(id, name string) error {
	dir, err := s.Dir(id)
	if err != nil {
		return err
	}
	if name == "" || filepath.Base(name) != name || !strings.HasSuffix(strings.ToLower(name), ".zip") {
		return fmt.Errorf("无效的备份文件")
	}
	target := filepath.Join(dir, "backup", name)
	if err := os.Remove(target); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("备份文件不存在")
		}
		return err
	}
	return nil
}
