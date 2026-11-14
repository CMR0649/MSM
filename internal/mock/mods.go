package mock

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Mod struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Enabled bool   `json:"enabled"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

func (s *Store) modsDir(id string) (string, error) {
	dir, err := s.Dir(id)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mods"), nil
}

func (s *Store) Mods(id string) ([]Mod, error) {
	dir, err := s.modsDir(id)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Mod{}, nil
		}
		return nil, err
	}
	out := make([]Mod, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		file := entry.Name()
		enabled := strings.HasSuffix(file, ".jar")
		disabled := strings.HasSuffix(file, ".jar.disabled")
		if !enabled && !disabled {
			continue
		}
		name := strings.TrimSuffix(file, ".disabled")
		name = strings.TrimSuffix(name, ".jar")
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, Mod{Name: name, File: file, Enabled: enabled, Size: info.Size(), ModTime: info.ModTime().Unix()})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

func (s *Store) ToggleMod(id, file string) error {
	dir, err := s.modsDir(id)
	if err != nil {
		return err
	}
	target, err := safePath(dir, filepath.Base(file))
	if err != nil {
		return err
	}
	if strings.HasSuffix(target, ".disabled") {
		return os.Rename(target, strings.TrimSuffix(target, ".disabled"))
	}
	if !strings.HasSuffix(target, ".jar") {
		return fmt.Errorf("不是模组文件")
	}
	return os.Rename(target, target+".disabled")
}

func (s *Store) DeleteMod(id, file string) error {
	dir, err := s.modsDir(id)
	if err != nil {
		return err
	}
	target, err := safePath(dir, filepath.Base(file))
	if err != nil {
		return err
	}
	return os.Remove(target)
}

func (s *Store) SaveMod(id, filename string, reader io.Reader) error {
	dir, err := s.modsDir(id)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := filepath.Base(filename)
	if name == "." || name == ".." || !strings.HasSuffix(name, ".jar") {
		return fmt.Errorf("仅支持 .jar 模组")
	}
	return writeReader(filepath.Join(dir, name), reader)
}

func (s *Store) SaveFile(id, relDir, filename string, reader io.Reader) error {
	dir, err := s.Dir(id)
	if err != nil {
		return err
	}
	base, err := safePath(dir, relDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return err
	}
	name := filepath.Base(filename)
	if name == "." || name == ".." {
		return fmt.Errorf("无效文件名")
	}
	return writeReader(filepath.Join(base, name), reader)
}

func (s *Store) CreatePath(id, rel string, dir bool) error {
	root, err := s.Dir(id)
	if err != nil {
		return err
	}
	target, err := safePath(root, rel)
	if err != nil {
		return err
	}
	if target == root {
		return fmt.Errorf("无效路径")
	}
	if dir {
		return os.Mkdir(target, 0o755)
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

func (s *Store) DeletePath(id, rel string) error {
	root, err := s.Dir(id)
	if err != nil {
		return err
	}
	if strings.TrimSpace(rel) == "" {
		return fmt.Errorf("不能删除服务器根目录")
	}
	target, err := safePath(root, rel)
	if err != nil {
		return err
	}
	if target == root {
		return fmt.Errorf("不能删除服务器根目录")
	}
	return os.RemoveAll(target)
}

func writeReader(path string, reader io.Reader) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func (s *Store) ImportMods(id string, paths []string) (int, error) {
	imported := 0
	for _, src := range paths {
		if !strings.HasSuffix(strings.ToLower(src), ".jar") {
			continue
		}
		file, err := os.Open(src)
		if err != nil {
			return imported, err
		}
		err = s.SaveMod(id, filepath.Base(src), file)
		file.Close()
		if err != nil {
			return imported, err
		}
		imported++
	}
	return imported, nil
}
