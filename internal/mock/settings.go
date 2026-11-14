package mock

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func (s *Store) Settings(id string) (map[string]string, int, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return nil, 0, fmt.Errorf("server not found")
	}
	memory := srv.MemoryLimitMB
	dir := filepath.Join(s.root, srv.ID)
	s.mu.Unlock()
	props, err := readProperties(filepath.Join(dir, "server.properties"))
	if err != nil {
		return nil, 0, err
	}
	return props, memory, nil
}

func (s *Store) UpdateSettings(id string, props map[string]string, memoryMB int) (Server, error) {
	if memoryMB < 512 || memoryMB > 65536 {
		return Server{}, fmt.Errorf("内存需要在 512–65536 MB 之间")
	}
	if portText, ok := props["server-port"]; ok {
		port, err := strconv.Atoi(strings.TrimSpace(portText))
		if err != nil || port < 1 || port > 65535 {
			return Server{}, fmt.Errorf("端口需要在 1–65535 之间")
		}
	}
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return Server{}, fmt.Errorf("server not found")
	}
	dir := filepath.Join(s.root, srv.ID)
	existing, err := readProperties(filepath.Join(dir, "server.properties"))
	if err != nil && !os.IsNotExist(err) {
		s.mu.Unlock()
		return Server{}, err
	}
	if existing == nil {
		existing = make(map[string]string)
	}
	for key, value := range props {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		existing[key] = value
	}
	if err := writeProperties(filepath.Join(dir, "server.properties"), existing); err != nil {
		s.mu.Unlock()
		return Server{}, err
	}
	srv.MemoryLimitMB = memoryMB
	if v, ok := existing["server-port"]; ok {
		if port, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			srv.Port = port
		}
	}
	s.saveLocked()
	out := s.snapshotLocked(srv)
	s.mu.Unlock()
	return out, nil
}

func readProperties(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	out := make(map[string]string)
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.TrimSpace(line[eq+1:])
		if key != "" {
			out[key] = value
		}
	}
	return out, nil
}

func writeProperties(path string, props map[string]string) error {
	keys := make([]string, 0, len(props))
	for key := range props {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, key := range keys {
		value := strings.ReplaceAll(props[key], "\r", " ")
		value = strings.ReplaceAll(value, "\n", " ")
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(value)
		b.WriteByte('\n')
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
