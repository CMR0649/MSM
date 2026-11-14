package mock

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type PlayerInfo struct {
	Name   string `json:"name"`
	UUID   string `json:"uuid,omitempty"`
	Online bool   `json:"online"`
	Op     bool   `json:"op"`
	Banned bool   `json:"banned"`
}

type userCacheEntry struct {
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

type opEntry struct {
	UUID                string `json:"uuid"`
	Name                string `json:"name"`
	Level               int    `json:"level"`
	BypassesPlayerLimit bool   `json:"bypassesPlayerLimit"`
}

type banEntry struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	Created string `json:"created"`
	Source  string `json:"source"`
	Expires string `json:"expires"`
	Reason  string `json:"reason"`
}

var playerNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,16}$`)

func (s *Store) Players(id string) ([]PlayerInfo, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server not found")
	}
	online := make(map[string]bool, len(s.online[id]))
	for name := range s.online[id] {
		online[name] = true
	}
	s.mu.Unlock()
	dir := filepath.Join(s.root, srv.ID)
	cache := make([]userCacheEntry, 0)
	_ = readJSONFile(filepath.Join(dir, "usercache.json"), &cache)
	ops := make([]opEntry, 0)
	_ = readJSONFile(filepath.Join(dir, "ops.json"), &ops)
	bans := make([]banEntry, 0)
	_ = readJSONFile(filepath.Join(dir, "banned-players.json"), &bans)
	opNames := make(map[string]bool, len(ops))
	opUUIDs := make(map[string]bool, len(ops))
	for _, entry := range ops {
		opNames[strings.ToLower(entry.Name)] = true
		opUUIDs[strings.ToLower(entry.UUID)] = true
	}
	banNames := make(map[string]bool, len(bans))
	banUUIDs := make(map[string]bool, len(bans))
	for _, entry := range bans {
		banNames[strings.ToLower(entry.Name)] = true
		banUUIDs[strings.ToLower(entry.UUID)] = true
	}
	byName := make(map[string]*PlayerInfo)
	for _, entry := range cache {
		if entry.Name == "" {
			continue
		}
		info := &PlayerInfo{
			Name: entry.Name, UUID: entry.UUID, Online: online[entry.Name],
			Op:     opNames[strings.ToLower(entry.Name)] || opUUIDs[strings.ToLower(entry.UUID)],
			Banned: banNames[strings.ToLower(entry.Name)] || banUUIDs[strings.ToLower(entry.UUID)],
		}
		byName[entry.Name] = info
		delete(online, entry.Name)
	}
	for name, uuid := range onlinePlayersUUIDs(dir) {
		if _, ok := byName[name]; ok {
			continue
		}
		if name == "" {
			continue
		}
		byName[name] = &PlayerInfo{
			Name: name, UUID: uuid, Online: true,
			Op: opNames[strings.ToLower(name)], Banned: banNames[strings.ToLower(name)],
		}
	}
	// Online players observed in the console are authoritative even when the
	// usercache is stale.
	for name := range online {
		if info, ok := byName[name]; ok {
			info.Online = true
			continue
		}
		byName[name] = &PlayerInfo{Name: name, Online: true}
	}
	out := make([]PlayerInfo, 0, len(byName))
	for _, info := range byName {
		out = append(out, *info)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Online != out[j].Online {
			return out[i].Online
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

func onlinePlayersUUIDs(dir string) map[string]string {
	out := make(map[string]string)
	var cache []userCacheEntry
	if readJSONFile(filepath.Join(dir, "usercache.json"), &cache) == nil {
		for _, entry := range cache {
			out[entry.Name] = entry.UUID
		}
	}
	return out
}

func (s *Store) PlayerAction(id, name, action, value string) error {
	name = strings.TrimSpace(name)
	if !playerNamePattern.MatchString(name) {
		return fmt.Errorf("无效的玩家名称")
	}
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server not found")
	}
	running := srv.Status == StatusRunning
	online := s.online[id][name]
	dir := filepath.Join(s.root, srv.ID)
	s.mu.Unlock()

	if running {
		if !online && (action == "gamemode" || action == "kill") {
			return fmt.Errorf("玩家不在线")
		}
		var command string
		switch action {
		case "op":
			command = "op " + name
		case "deop":
			command = "deop " + name
		case "ban":
			command = "ban " + name
		case "unban":
			command = "pardon " + name
		case "gamemode":
			if !validGameMode(value) {
				return fmt.Errorf("无效的游戏模式")
			}
			command = "gamemode " + value + " " + name
		case "kill":
			command = "kill " + name
		default:
			return fmt.Errorf("未知操作")
		}
		if err := s.Command(id, command); err != nil {
			return err
		}
		// Vanilla/Paper can apply op/deop/ban/pardon to offline players too.
		// Keep the JSON files in sync as a fallback; gamemode/kill only apply
		// while the player is online.
		if online {
			return nil
		}
		switch action {
		case "op", "deop", "ban", "unban":
			// Continue to the file update below.
		default:
			return nil
		}
	}

	uuid := playerUUID(dir, name)
	switch action {
	case "op", "deop":
		if uuid == "" {
			return fmt.Errorf("找不到玩家 UUID")
		}
		return updateOps(filepath.Join(dir, "ops.json"), name, uuid, action == "op")
	case "ban", "unban":
		return updateBans(filepath.Join(dir, "banned-players.json"), name, uuid, action == "ban")
	case "gamemode", "kill":
		return fmt.Errorf("玩家不在线")
	default:
		return fmt.Errorf("未知操作")
	}
}

func validGameMode(value string) bool {
	switch value {
	case "survival", "creative", "adventure", "spectator":
		return true
	}
	return false
}

func playerUUID(dir, name string) string {
	var cache []userCacheEntry
	_ = readJSONFile(filepath.Join(dir, "usercache.json"), &cache)
	for _, entry := range cache {
		if strings.EqualFold(entry.Name, name) {
			return entry.UUID
		}
	}
	return ""
}

func updateOps(path, name, uuid string, op bool) error {
	entries := make([]opEntry, 0)
	if err := readJSONFile(path, &entries); err != nil && !os.IsNotExist(err) {
		return err
	}
	out := entries[:0]
	found := false
	for _, entry := range entries {
		if strings.EqualFold(entry.Name, name) {
			found = true
			if op {
				out = append(out, opEntry{UUID: uuid, Name: name, Level: 4})
			}
			continue
		}
		out = append(out, entry)
	}
	if op && !found {
		out = append(out, opEntry{UUID: uuid, Name: name, Level: 4})
	}
	return writeJSONFile(path, out)
}

func updateBans(path, name, uuid string, banned bool) error {
	entries := make([]banEntry, 0)
	if err := readJSONFile(path, &entries); err != nil && !os.IsNotExist(err) {
		return err
	}
	out := entries[:0]
	found := false
	for _, entry := range entries {
		if strings.EqualFold(entry.Name, name) {
			found = true
			if banned {
				out = append(out, banEntry{
					UUID: uuid, Name: name, Created: time.Now().UTC().Format(time.RFC3339),
					Source: "MSM", Expires: "forever", Reason: "Banned by an operator.",
				})
			}
			continue
		}
		out = append(out, entry)
	}
	if banned && !found {
		out = append(out, banEntry{
			UUID: uuid, Name: name, Created: time.Now().UTC().Format(time.RFC3339),
			Source: "MSM", Expires: "forever", Reason: "Banned by an operator.",
		})
	}
	return writeJSONFile(path, out)
}

func readJSONFile(path string, target any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil
	}
	return json.Unmarshal(b, target)
}

func writeJSONFile(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
