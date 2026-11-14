package mock

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Dir     bool   `json:"dir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

func (s *Store) Dir(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	srv, ok := s.servers[id]
	if !ok {
		return "", fmt.Errorf("server not found")
	}
	return filepath.Join(s.root, srv.ID), nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server not found")
	}
	if srv.Status == StatusRunning || srv.Status == StatusStarting || srv.Status == StatusStopping {
		s.mu.Unlock()
		return fmt.Errorf("请先停止服务器")
	}
	dir := filepath.Join(s.root, srv.ID)
	delete(s.servers, id)
	delete(s.procs, id)
	delete(s.lines, id)
	delete(s.history, id)
	next := s.order[:0]
	for _, item := range s.order {
		if item != id {
			next = append(next, item)
		}
	}
	s.order = next
	s.saveLocked()
	s.mu.Unlock()
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	s.emit(Event{Type: "deleted", ServerID: id})
	return nil
}

func (s *Store) Files(id, rel string) ([]FileEntry, error) {
	dir, err := s.Dir(id)
	if err != nil {
		return nil, err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	target, err := safePath(root, rel)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return nil, err
	}
	out := make([]FileEntry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		full := filepath.Join(target, entry.Name())
		relPath, err := filepath.Rel(root, full)
		if err != nil {
			continue
		}
		out = append(out, FileEntry{
			Name: entry.Name(), Path: filepath.ToSlash(relPath), Dir: entry.IsDir(),
			Size: info.Size(), ModTime: info.ModTime().Unix(),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

func (s *Store) FilePath(id, rel string) (string, error) {
	dir, err := s.Dir(id)
	if err != nil {
		return "", err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return safePath(root, rel)
}

func safePath(root, rel string) (string, error) {
	rel = strings.TrimPrefix(filepath.Clean("/"+rel), "/")
	target := filepath.Join(root, filepath.FromSlash(rel))
	check, err := filepath.Rel(root, target)
	if err != nil || check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) || filepath.IsAbs(check) {
		return "", fmt.Errorf("invalid path")
	}
	return target, nil
}

func (s *Store) Logs(id string, limit int) ([]string, error) {
	dir, err := s.Dir(id)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "logs", "latest.log")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return lines, nil
}
