package mock

import (
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Tnze/go-mc/nbt"
)

type World struct {
	Name      string            `json:"name"`
	Seed      string            `json:"seed"`
	Rules     map[string]string `json:"rules"`
	Generated bool              `json:"generated"`
	Running   bool              `json:"running"`
}

func (s *Store) World(id string) (World, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return World{}, fmt.Errorf("server not found")
	}
	dir := filepath.Join(s.root, srv.ID, "world")
	running := srv.Status == StatusRunning || srv.Status == StatusStarting
	s.mu.Unlock()

	levelPath := filepath.Join(dir, "level.dat")
	if _, err := os.Stat(levelPath); err != nil {
		return World{Name: "world", Rules: map[string]string{}, Generated: false, Running: running}, nil
	}
	root, err := readLevelDat(levelPath)
	if err != nil {
		return World{}, err
	}
	data, _ := root["Data"].(map[string]any)
	rules := map[string]string{}
	if rawRules, ok := data["GameRules"].(map[string]any); ok {
		for key, value := range rawRules {
			if text, ok := value.(string); ok {
				rules[key] = text
			}
		}
	}
	seed := ""
	seedValue, hasSeed := data["RandomSeed"]
	if !hasSeed {
		seedValue, hasSeed = data["Seed"]
	}
	if hasSeed {
		switch n := seedValue.(type) {
		case int64:
			seed = strconv.FormatInt(n, 10)
		case int32:
			seed = strconv.FormatInt(int64(n), 10)
		case int:
			seed = strconv.Itoa(n)
		}
	}
	return World{Name: "world", Seed: seed, Rules: rules, Generated: true, Running: running}, nil
}

func (s *Store) UpdateWorldRules(id string, rules map[string]bool) (World, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return World{}, fmt.Errorf("server not found")
	}
	if srv.Status == StatusRunning || srv.Status == StatusStarting || srv.Status == StatusStopping {
		s.mu.Unlock()
		return World{}, fmt.Errorf("请先停止服务器再修改世界规则")
	}
	levelPath := filepath.Join(s.root, srv.ID, "world", "level.dat")
	s.mu.Unlock()

	root, err := readLevelDat(levelPath)
	if err != nil {
		return World{}, err
	}
	data, _ := root["Data"].(map[string]any)
	if data == nil {
		return World{}, fmt.Errorf("level.dat 缺少 Data")
	}
	gameRules, _ := data["GameRules"].(map[string]any)
	if gameRules == nil {
		gameRules = map[string]any{}
		data["GameRules"] = gameRules
	}
	for key, value := range rules {
		gameRules[key] = strconv.FormatBool(value)
	}
	if err := writeLevelDat(levelPath, root); err != nil {
		return World{}, err
	}
	return s.World(id)
}

func readLevelDat(path string) (map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	root := map[string]any{}
	if _, err := nbt.NewDecoder(gz).Decode(&root); err != nil {
		return nil, err
	}
	return root, nil
}

func writeLevelDat(path string, root map[string]any) error {
	raw, err := nbt.Marshal(root)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(f)
	if _, err := gz.Write(raw); err != nil {
		f.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
