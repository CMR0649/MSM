package mock

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	StatusRunning  = "running"
	StatusStopped  = "stopped"
	StatusStarting = "starting"
	StatusStopping = "stopping"
	StatusError    = "error"
)

type Server struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Status        string  `json:"status"`
	Core          string  `json:"core"`
	CoreVersion   string  `json:"coreVersion"`
	Version       string  `json:"version"`
	Address       string  `json:"address"`
	Port          int     `json:"port"`
	PlayersOnline int     `json:"playersOnline"`
	PlayersMax    int     `json:"playersMax"`
	MemoryLimitMB int     `json:"memoryLimitMB"`
	MemoryUsedMB  int     `json:"memoryUsedMB"`
	CPU           float64 `json:"cpu"`
	TPS           float64 `json:"tps"`
	UptimeSeconds int64   `json:"uptimeSeconds"`
	Directory     string  `json:"directory"`
	Motd          string  `json:"motd"`
	JavaPath      string  `json:"javaPath,omitempty"`
	JavaVersion   string  `json:"javaVersion,omitempty"`
}

type Point struct {
	T        int64   `json:"t"`
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memoryMB"`
	Players  int     `json:"players"`
	TPS      float64 `json:"tps"`
	NetInKB  float64 `json:"netInKB"`
	NetOutKB float64 `json:"netOutKB"`
}

type ConsoleLine struct {
	T     int64  `json:"t"`
	Level string `json:"level"`
	Text  string `json:"text"`
}

type Event struct {
	Type     string `json:"type"`
	ServerID string `json:"serverId,omitempty"`
	Data     any    `json:"data,omitempty"`
}

type Store struct {
	mu       sync.Mutex
	servers  map[string]*Server
	order    []string
	started  map[string]time.Time
	onChange func(Event)
}

func NewStore() *Store {
	s := &Store{
		servers: make(map[string]*Server),
		started: make(map[string]time.Time),
	}
	s.add(Server{
		ID: "survival", Name: "生存服", Status: StatusRunning,
		Core: "Paper", CoreVersion: "Build 423", Version: "1.21.4", Address: "192.168.1.10", Port: 25565,
		PlayersOnline: 12, PlayersMax: 20, MemoryLimitMB: 8192, MemoryUsedMB: 5320,
		CPU: 34.6, TPS: 19.94, UptimeSeconds: 3*3600 + 12*60,
		Directory: "servers/survival", Motd: "MSM 生存服 · 原版体验",
	})
	s.add(Server{
		ID: "creative", Name: "创造服", Status: StatusStopped,
		Core: "Fabric", CoreVersion: "0.16.9", Version: "1.21.4", Address: "192.168.1.10", Port: 25566,
		PlayersOnline: 0, PlayersMax: 10, MemoryLimitMB: 4096,
		Directory: "servers/creative", Motd: "自由建造",
	})
	s.add(Server{
		ID: "modded", Name: "整合包测试", Status: StatusRunning,
		Core: "NeoForge", CoreVersion: "21.1.80", Version: "1.21.1", Address: "192.168.1.10", Port: 25567,
		PlayersOnline: 3, PlayersMax: 8, MemoryLimitMB: 12288, MemoryUsedMB: 9024,
		CPU: 58.2, TPS: 19.61, UptimeSeconds: 51 * 60,
		Directory: "servers/modded", Motd: "Create + Farmer's Delight",
	})
	s.add(Server{
		ID: "skyblock", Name: "空岛", Status: StatusStopped,
		Core: "Purpur", CoreVersion: "Build 2194", Version: "1.20.6", Address: "192.168.1.10", Port: 25568,
		PlayersOnline: 0, PlayersMax: 16, MemoryLimitMB: 6144,
		Directory: "servers/skyblock", Motd: "空岛生存",
	})
	s.started["survival"] = time.Now().Add(-(3*3600 + 12*60) * time.Second)
	s.started["modded"] = time.Now().Add(-51 * time.Minute)
	return s
}

func (s *Store) add(srv Server) {
	s.servers[srv.ID] = &srv
	s.order = append(s.order, srv.ID)
}

func (s *Store) SetOnChange(fn func(Event)) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

func (s *Store) emit(ev Event) {
	s.mu.Lock()
	fn := s.onChange
	s.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
}

func (s *Store) snapshotLocked(srv *Server) Server {
	out := *srv
	if srv.Status == StatusRunning {
		if t, ok := s.started[srv.ID]; ok {
			out.UptimeSeconds = int64(time.Since(t).Seconds())
		}
		p := pointAt(*srv, time.Now())
		out.CPU = p.CPU
		out.MemoryUsedMB = p.MemoryMB
		out.PlayersOnline = p.Players
		out.TPS = p.TPS
	} else {
		out.CPU = 0
		out.MemoryUsedMB = 0
		out.PlayersOnline = 0
		out.TPS = 0
		out.UptimeSeconds = 0
	}
	return out
}

func (s *Store) List() []Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Server, 0, len(s.order))
	for _, id := range s.order {
		if srv, ok := s.servers[id]; ok {
			out = append(out, s.snapshotLocked(srv))
		}
	}
	return out
}

func (s *Store) Get(id string) (Server, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	srv, ok := s.servers[id]
	if !ok {
		return Server{}, false
	}
	return s.snapshotLocked(srv), true
}

func (s *Store) Power(id, action string) (Server, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return Server{}, fmt.Errorf("server not found")
	}
	switch action {
	case "start":
		if srv.Status != StatusStopped && srv.Status != StatusError {
			s.mu.Unlock()
			return Server{}, fmt.Errorf("server is %s", srv.Status)
		}
		srv.Status = StatusStarting
		s.started[id] = time.Now()
		s.mu.Unlock()
		s.emit(Event{Type: "status", ServerID: id, Data: StatusStarting})
		go s.finish(id, StatusRunning, 2*time.Second)
	case "stop":
		if srv.Status != StatusRunning {
			s.mu.Unlock()
			return Server{}, fmt.Errorf("server is %s", srv.Status)
		}
		srv.Status = StatusStopping
		s.mu.Unlock()
		s.emit(Event{Type: "status", ServerID: id, Data: StatusStopping})
		go s.finish(id, StatusStopped, 2*time.Second)
	case "restart":
		if srv.Status != StatusRunning {
			s.mu.Unlock()
			return Server{}, fmt.Errorf("server is %s", srv.Status)
		}
		srv.Status = StatusStopping
		s.mu.Unlock()
		s.emit(Event{Type: "status", ServerID: id, Data: StatusStopping})
		go func() {
			time.Sleep(2 * time.Second)
			s.setStatus(id, StatusStarting)
			s.started[id] = time.Now()
			time.Sleep(2 * time.Second)
			s.setStatus(id, StatusRunning)
		}()
	default:
		s.mu.Unlock()
		return Server{}, fmt.Errorf("unknown action %q", action)
	}
	s.mu.Lock()
	out := s.snapshotLocked(srv)
	s.mu.Unlock()
	return out, nil
}

func (s *Store) finish(id, status string, d time.Duration) {
	time.Sleep(d)
	s.setStatus(id, status)
}

func (s *Store) setStatus(id, status string) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return
	}
	srv.Status = status
	s.mu.Unlock()
	s.emit(Event{Type: "status", ServerID: id, Data: status})
}

func (s *Store) Create(name, core, coreVersion, version string, port, memoryMB int, javaPath, javaVersion string) (Server, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Server{}, fmt.Errorf("name is required")
	}
	if core == "" {
		core = "Paper"
	}
	if version == "" {
		version = "1.21.4"
	}
	if coreVersion == "" && core != "Vanilla" && core != "Snapshot" {
		coreVersion = "latest"
	}
	if port < 1 || port > 65535 {
		port = 25569
	}
	if memoryMB < 512 {
		memoryMB = 2048
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := randomID()
	srv := &Server{
		ID: id, Name: name, Status: StatusStopped, Core: core, CoreVersion: coreVersion, Version: version,
		Address: "192.168.1.10", Port: port, PlayersMax: 20, MemoryLimitMB: memoryMB,
		Directory: "servers/" + id, Motd: name,
		JavaPath: javaPath, JavaVersion: javaVersion,
	}
	s.add(*srv)
	out := s.snapshotLocked(srv)
	go s.emit(Event{Type: "created", Data: out})
	return out, nil
}

func (s *Store) Metrics(id, rng string) ([]Point, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server not found")
	}
	base := *srv
	s.mu.Unlock()

	step, count := rangeParams(rng)
	now := time.Now()
	out := make([]Point, 0, count)
	for i := 0; i < count; i++ {
		t := now.Add(-time.Duration(count-1-i) * step)
		out = append(out, pointAt(base, t))
	}
	return out, nil
}

func (s *Store) Current(id string) (Point, bool) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return Point{}, false
	}
	base := *srv
	s.mu.Unlock()
	return pointAt(base, time.Now()), true
}

func (s *Store) Console(id string, limit int) ([]ConsoleLine, error) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server not found")
	}
	base := *srv
	s.mu.Unlock()
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	now := time.Now()
	pool := consolePool(base)
	out := make([]ConsoleLine, 0, limit)
	for i := 0; i < limit; i++ {
		line := pool[(i+int(now.Unix()/3))%len(pool)]
		out = append(out, ConsoleLine{
			T:     now.Add(-time.Duration(limit-i) * 3 * time.Second).Unix(),
			Level: line.level,
			Text:  line.text,
		})
	}
	return out, nil
}

func (s *Store) NextConsole(id string) (ConsoleLine, bool) {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok || srv.Status != StatusRunning {
		s.mu.Unlock()
		return ConsoleLine{}, false
	}
	base := *srv
	s.mu.Unlock()
	pool := consolePool(base)
	line := pool[int(time.Now().Unix()/4)%len(pool)]
	return ConsoleLine{T: time.Now().Unix(), Level: line.level, Text: line.text}, true
}

func pointAt(srv Server, t time.Time) Point {
	if srv.Status != StatusRunning {
		return Point{T: t.Unix()}
	}
	seed := float64(len(srv.ID)*17 + srv.Port)
	phase := float64(t.Unix())/60 + seed
	cpu := 34 + 16*math.Sin(phase/11) + 7*math.Sin(phase/3.1) + 4*math.Sin(phase/1.7) + 2.2*math.Sin(float64(t.Unix())/2.7)
	if cpu < 5 {
		cpu = 5
	}
	if cpu > 96 {
		cpu = 96
	}
	mem := float64(srv.MemoryLimitMB) * (0.52 + 0.12*math.Sin(phase/17) + 0.04*math.Sin(phase/4) + 0.004*math.Sin(float64(t.Unix())/1.9))
	players := srv.PlayersOnline + int(2*math.Sin(phase/9))
	if players < 0 {
		players = 0
	}
	if players > srv.PlayersMax {
		players = srv.PlayersMax
	}
	return Point{
		T:        t.Unix(),
		CPU:      round1(cpu),
		MemoryMB: int(mem),
		Players:  players,
		TPS:      round2(19.9 + 0.1*math.Sin(phase/13) + 0.02*math.Sin(float64(t.Unix())/3.1)),
		NetInKB:  round1(180 + 90*math.Sin(phase/5.5) + 40*math.Sin(phase/1.9)),
		NetOutKB: round1(120 + 60*math.Sin(phase/6.2) + 25*math.Sin(phase/2.2)),
	}
}

func rangeParams(rng string) (time.Duration, int) {
	switch rng {
	case "15m":
		return 5 * time.Second, 180
	case "6h":
		return 2 * time.Minute, 180
	case "24h":
		return 10 * time.Minute, 144
	case "7d":
		return time.Hour, 168
	default:
		return 30 * time.Second, 120
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

type line struct {
	level string
	text  string
}

func consolePool(srv Server) []line {
	return []line{
		{"INFO", fmt.Sprintf("[Server thread/INFO]: Starting minecraft server version %s", srv.Version)},
		{"INFO", "[Server thread/INFO]: Loading properties"},
		{"INFO", "[Server thread/INFO]: Default game type: SURVIVAL"},
		{"INFO", fmt.Sprintf("[Server thread/INFO]: This server is running %s", srv.Core)},
		{"INFO", "[Server thread/INFO]: Preparing level \"world\""},
		{"INFO", "[Server thread/INFO]: Preparing spawn area: 42%"},
		{"INFO", "[Server thread/INFO]: Done (4.812s)! For help, type \"help\""},
		{"INFO", fmt.Sprintf("[Server thread/INFO]: %s joined the game", "Steve")},
		{"INFO", fmt.Sprintf("[Server thread/INFO]: %s joined the game", "Alex")},
		{"INFO", "[Server thread/INFO]: Saving chunks for level 'ServerLevel[world]'/minecraft:overworld"},
		{"WARN", "[Server thread/WARN]: Can't keep up! Is the server overloaded? Running 2141ms behind"},
		{"INFO", "[Server thread/INFO]: <Steve> 有人要一起去下界吗"},
		{"INFO", "[Server thread/INFO]: <Alex> 等我挖完这组钻石"},
		{"INFO", "[Server thread/INFO]: Saved the game"},
	}
}

func randomID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func SortServers(list []Server) {
	sort.SliceStable(list, func(i, j int) bool { return list[i].Name < list[j].Name })
}
