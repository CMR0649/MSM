package mock

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CMR0649/MSM/internal/cores"
	"github.com/CMR0649/MSM/internal/winproc"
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
	Launcher      string  `json:"launcher,omitempty"`
	Error         string  `json:"error,omitempty"`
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

type CreateRequest struct {
	Name        string
	Core        string
	CoreVersion string
	Version     string
	Port        int
	MemoryMB    int
	JavaPath    string
	JavaVersion string
	AcceptEULA  bool
	Source      cores.Source
	Progress    func(cores.Progress)
	Log         func(string)
}

type process struct {
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	started  time.Time
	done     chan struct{}
	stopping bool
	lastCPU  uint64
	lastAt   time.Time
}

type Store struct {
	mu        sync.Mutex
	root      string
	storePath string
	servers   map[string]*Server
	order     []string
	procs     map[string]*process
	lines     map[string][]ConsoleLine
	history   map[string][]Point
	online    map[string]map[string]bool
	onChange  func(Event)
}

func NewStore(root string) *Store {
	s := &Store{
		root:      root,
		storePath: filepath.Join(root, "servers.json"),
		servers:   make(map[string]*Server),
		procs:     make(map[string]*process),
		lines:     make(map[string][]ConsoleLine),
		history:   make(map[string][]Point),
		online:    make(map[string]map[string]bool),
	}
	_ = os.MkdirAll(root, 0o755)
	s.load()
	return s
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

type persisted struct {
	Servers []persistedServer `json:"servers"`
}

// persistedServer is the durable part of a server. Runtime state comes from
// the process, while port/motd/max-players come from server.properties.
type persistedServer struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Core          string `json:"core"`
	CoreVersion   string `json:"coreVersion"`
	Version       string `json:"version"`
	MemoryLimitMB int    `json:"memoryLimitMB"`
	JavaPath      string `json:"javaPath,omitempty"`
	JavaVersion   string `json:"javaVersion,omitempty"`
	Launcher      string `json:"launcher,omitempty"`
}

func (s *Store) load() {
	b, err := os.ReadFile(s.storePath)
	if err != nil {
		return
	}
	var data persisted
	if json.Unmarshal(b, &data) != nil {
		return
	}
	for _, saved := range data.Servers {
		if saved.ID == "" {
			continue
		}
		dir := filepath.Join(s.root, saved.ID)
		port := 25565
		maxPlayers := 20
		motd := saved.Name
		if props, err := readProperties(filepath.Join(dir, "server.properties")); err == nil {
			if v, err := strconv.Atoi(strings.TrimSpace(props["server-port"])); err == nil && v > 0 && v <= 65535 {
				port = v
			}
			if v, err := strconv.Atoi(strings.TrimSpace(props["max-players"])); err == nil && v > 0 {
				maxPlayers = v
			}
			if v := strings.TrimSpace(props["motd"]); v != "" {
				motd = v
			}
		}
		srv := Server{
			ID: saved.ID, Name: saved.Name, Status: StatusStopped,
			Core: saved.Core, CoreVersion: saved.CoreVersion, Version: saved.Version,
			Address: localAddress(), Port: port, PlayersMax: maxPlayers,
			MemoryLimitMB: saved.MemoryLimitMB, Directory: "servers/" + saved.ID,
			Motd: motd, JavaPath: saved.JavaPath, JavaVersion: saved.JavaVersion,
			Launcher: saved.Launcher,
		}
		s.servers[srv.ID] = &srv
		s.order = append(s.order, srv.ID)
	}
	// Rewrite on load so legacy/runtime-only keys disappear from the file even
	// before the first state change.
	s.saveLocked()
}

func (s *Store) saveLocked() {
	data := persisted{Servers: make([]persistedServer, 0, len(s.order))}
	for _, id := range s.order {
		if srv, ok := s.servers[id]; ok {
			data.Servers = append(data.Servers, persistedServer{
				ID: srv.ID, Name: srv.Name, Core: srv.Core, CoreVersion: srv.CoreVersion,
				Version: srv.Version, MemoryLimitMB: srv.MemoryLimitMB,
				JavaPath: srv.JavaPath, JavaVersion: srv.JavaVersion, Launcher: srv.Launcher,
			})
		}
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(s.root, 0o755)
	tmp := s.storePath + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, s.storePath)
	}
}

func (s *Store) add(srv Server) {
	s.servers[srv.ID] = &srv
	s.order = append(s.order, srv.ID)
}

func (s *Store) snapshotLocked(srv *Server) Server {
	out := *srv
	if p := s.procs[srv.ID]; p != nil && srv.Status == StatusRunning {
		out.UptimeSeconds = int64(time.Since(p.started).Seconds())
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

func (s *Store) Create(ctx context.Context, req CreateRequest) (Server, error) {
	if err := ctx.Err(); err != nil {
		return Server{}, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return Server{}, fmt.Errorf("name is required")
	}
	if !req.AcceptEULA {
		return Server{}, fmt.Errorf("请先接受 Minecraft EULA")
	}
	if req.Port < 1 || req.Port > 65535 {
		return Server{}, fmt.Errorf("invalid port")
	}
	if req.MemoryMB < 512 {
		return Server{}, fmt.Errorf("memory must be at least 512 MB")
	}
	if req.Version == "" {
		return Server{}, fmt.Errorf("minecraft version is required")
	}
	if req.JavaPath == "" {
		return Server{}, fmt.Errorf("java runtime is required")
	}
	id := randomID()
	dir := filepath.Join(s.root, id)
	if req.Log != nil {
		req.Log(fmt.Sprintf("开始安装 %s %s", req.Core, req.Version))
	}
	result, err := cores.Install(ctx, cores.Request{
		Core:        req.Core,
		MCVersion:   req.Version,
		CoreVersion: req.CoreVersion,
		Dir:         dir,
		JavaPath:    req.JavaPath,
		Source:      req.Source,
		Progress:    req.Progress,
		Log:         req.Log,
	})
	if err != nil {
		_ = os.RemoveAll(dir)
		return Server{}, err
	}
	if err := ctx.Err(); err != nil {
		_ = os.RemoveAll(dir)
		return Server{}, err
	}
	if err := writeServerConfig(dir, req); err != nil {
		_ = os.RemoveAll(dir)
		return Server{}, err
	}
	if err := ctx.Err(); err != nil {
		_ = os.RemoveAll(dir)
		return Server{}, err
	}
	srv := Server{
		ID:            id,
		Name:          strings.TrimSpace(req.Name),
		Status:        StatusStopped,
		Core:          req.Core,
		CoreVersion:   result.CoreVersion,
		Version:       req.Version,
		Address:       localAddress(),
		Port:          req.Port,
		PlayersMax:    20,
		MemoryLimitMB: req.MemoryMB,
		Directory:     "servers/" + id,
		Motd:          strings.TrimSpace(req.Name),
		JavaPath:      req.JavaPath,
		JavaVersion:   req.JavaVersion,
		Launcher:      result.Launcher,
	}
	s.mu.Lock()
	s.add(srv)
	s.saveLocked()
	s.mu.Unlock()
	s.emit(Event{Type: "created", Data: srv})
	return srv, nil
}

func writeServerConfig(dir string, req CreateRequest) error {
	eula := "eula=false\n"
	if req.AcceptEULA {
		eula = "eula=true\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "eula.txt"), []byte(eula), 0o644); err != nil {
		return err
	}
	props := fmt.Sprintf("server-port=%d\nmotd=%s\nmax-players=20\nonline-mode=true\nlevel-name=world\n", req.Port, strings.ReplaceAll(req.Name, "\n", " "))
	return os.WriteFile(filepath.Join(dir, "server.properties"), []byte(props), 0o644)
}

func (s *Store) Power(id, action string) (Server, error) {
	switch action {
	case "start":
		if err := s.start(id); err != nil {
			return Server{}, err
		}
	case "stop":
		if err := s.stop(id); err != nil {
			return Server{}, err
		}
	case "restart":
		go func() {
			_ = s.stop(id)
			s.mu.Lock()
			for {
				p := s.procs[id]
				if p == nil {
					break
				}
				s.mu.Unlock()
				time.Sleep(500 * time.Millisecond)
				s.mu.Lock()
			}
			s.mu.Unlock()
			_ = s.start(id)
		}()
	default:
		return Server{}, fmt.Errorf("unknown action %q", action)
	}
	srv, ok := s.Get(id)
	if !ok {
		return Server{}, fmt.Errorf("server not found")
	}
	return srv, nil
}

func (s *Store) start(id string) error {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server not found")
	}
	if srv.Status == StatusRunning || srv.Status == StatusStarting || srv.Status == StatusStopping {
		s.mu.Unlock()
		return fmt.Errorf("server is %s", srv.Status)
	}
	cmd, stdin, stdout, stderr, err := s.commandForLocked(srv)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	p := &process{cmd: cmd, stdin: stdin, started: time.Now(), done: make(chan struct{})}
	s.procs[id] = p
	s.online[id] = make(map[string]bool)
	srv.PlayersOnline = 0
	srv.Status = StatusStarting
	srv.Error = ""
	s.saveLocked()
	snapshot := s.snapshotLocked(srv)
	s.mu.Unlock()
	s.emit(Event{Type: "status", ServerID: id, Data: StatusStarting})
	if err := cmd.Start(); err != nil {
		s.mu.Lock()
		delete(s.procs, id)
		srv.Status = StatusError
		srv.Error = err.Error()
		s.saveLocked()
		s.mu.Unlock()
		s.emit(Event{Type: "status", ServerID: id, Data: StatusError})
		return err
	}
	_ = snapshot
	go s.readPipe(id, p, stdout)
	go s.readPipe(id, p, stderr)
	go s.wait(id, p)
	return nil
}

func (s *Store) commandForLocked(srv *Server) (*exec.Cmd, io.WriteCloser, io.ReadCloser, io.ReadCloser, error) {
	dir := filepath.Join(s.root, srv.ID)
	launcher := srv.Launcher
	if launcher == "" {
		launcher = "server.jar"
	}
	javaHome := filepath.Dir(filepath.Dir(srv.JavaPath))
	env := append(os.Environ(), "JAVA_HOME="+javaHome, "PATH="+filepath.Dir(srv.JavaPath)+string(os.PathListSeparator)+os.Getenv("PATH"))
	var cmd *exec.Cmd
	if strings.HasSuffix(strings.ToLower(launcher), ".sh") {
		if err := writeJVMArgs(dir, srv.MemoryLimitMB); err != nil {
			return nil, nil, nil, nil, err
		}
		cmd = exec.Command("/bin/sh", launcher, "nogui")
	} else if strings.HasSuffix(strings.ToLower(launcher), ".bat") {
		if err := writeJVMArgs(dir, srv.MemoryLimitMB); err != nil {
			return nil, nil, nil, nil, err
		}
		cmd = exec.Command("cmd", "/c", launcher, "nogui")
	} else {
		cmd = exec.Command(srv.JavaPath, "-Xms"+strconv.Itoa(srv.MemoryLimitMB/2)+"M", "-Xmx"+strconv.Itoa(srv.MemoryLimitMB)+"M", "-Dfile.encoding=UTF-8", "-jar", launcher, "nogui")
	}
	winproc.Hide(cmd)
	cmd.Dir = dir
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return cmd, stdin, stdout, stderr, nil
}

func writeJVMArgs(dir string, memoryMB int) error {
	body := fmt.Sprintf("-Xms%dM\n-Xmx%dM\n", memoryMB/2, memoryMB)
	return os.WriteFile(filepath.Join(dir, "user_jvm_args.txt"), []byte(body), 0o644)
}

func (s *Store) readPipe(id string, p *process, pipe io.ReadCloser) {
	if pipe == nil {
		return
	}
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		s.handleLine(id, sc.Text())
	}
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func (s *Store) handleLine(id, raw string) {
	line := ansiPattern.ReplaceAllString(raw, "")
	level := "INFO"
	if strings.Contains(line, "WARN]") {
		level = "WARN"
	} else if strings.Contains(line, "ERROR]") || strings.Contains(line, "FATAL]") {
		level = "ERROR"
	}
	text := line
	if strings.HasPrefix(text, "[") {
		if idx := strings.Index(text, "]: "); idx >= 0 {
			text = text[idx+3:]
		}
	}
	broadcast := ConsoleLine{T: time.Now().Unix(), Level: level, Text: text}
	s.mu.Lock()
	s.lines[id] = append(s.lines[id], broadcast)
	if len(s.lines[id]) > 1000 {
		s.lines[id] = s.lines[id][len(s.lines[id])-1000:]
	}
	statusChanged := false
	if srv := s.servers[id]; srv != nil {
		oldStatus := srv.Status
		if strings.Contains(text, "Done (") {
			srv.Status = StatusRunning
		} else if strings.Contains(text, "Stopping server") {
			srv.Status = StatusStopping
		} else if strings.Contains(text, "joined the game") {
			if name := playerEventName(text, " joined the game"); name != "" {
				if s.online[id] == nil {
					s.online[id] = make(map[string]bool)
				}
				s.online[id][name] = true
				srv.PlayersOnline = len(s.online[id])
			}
		} else if strings.Contains(text, "left the game") {
			if name := playerEventName(text, " left the game"); name != "" {
				delete(s.online[id], name)
				srv.PlayersOnline = len(s.online[id])
			}
		}
		statusChanged = srv.Status != oldStatus
	}
	s.mu.Unlock()
	s.emit(Event{Type: "console", ServerID: id, Data: broadcast})
	if statusChanged {
		s.emit(Event{Type: "status", ServerID: id, Data: s.status(id)})
	}
}

func playerEventName(text, suffix string) string {
	idx := strings.Index(text, suffix)
	if idx <= 0 {
		return ""
	}
	name := strings.TrimSpace(text[:idx])
	if playerNamePattern.MatchString(name) {
		return name
	}
	return ""
}

func (s *Store) status(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if srv := s.servers[id]; srv != nil {
		return srv.Status
	}
	return StatusStopped
}

func (s *Store) wait(id string, p *process) {
	err := p.cmd.Wait()
	close(p.done)
	s.mu.Lock()
	current := s.procs[id]
	if current == p {
		delete(s.procs, id)
	}
	srv := s.servers[id]
	if srv != nil {
		if srv.Status == StatusStopping {
			srv.Status = StatusStopped
		} else if err != nil {
			srv.Status = StatusError
			srv.Error = err.Error()
		} else {
			srv.Status = StatusStopped
		}
		srv.CPU = 0
		srv.MemoryUsedMB = 0
		srv.PlayersOnline = 0
		delete(s.online, id)
		srv.TPS = 0
		srv.UptimeSeconds = 0
		s.saveLocked()
	}
	s.mu.Unlock()
	s.emit(Event{Type: "status", ServerID: id, Data: s.status(id)})
}

func (s *Store) stop(id string) error {
	s.mu.Lock()
	srv, ok := s.servers[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server not found")
	}
	p := s.procs[id]
	if p == nil {
		srv.Status = StatusStopped
		s.mu.Unlock()
		return nil
	}
	if srv.Status != StatusRunning && srv.Status != StatusStarting {
		s.mu.Unlock()
		return fmt.Errorf("server is %s", srv.Status)
	}
	srv.Status = StatusStopping
	p.stopping = true
	_, _ = io.WriteString(p.stdin, "stop\n")
	s.mu.Unlock()
	s.emit(Event{Type: "status", ServerID: id, Data: StatusStopping})
	go func() {
		select {
		case <-p.done:
		case <-time.After(20 * time.Second):
			_ = p.cmd.Process.Kill()
		}
	}()
	return nil
}

func (s *Store) Metrics(id, rng string) ([]Point, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.servers[id]; !ok {
		return nil, fmt.Errorf("server not found")
	}
	points := s.history[id]
	if len(points) == 0 {
		return []Point{}, nil
	}
	duration := parseRange(rng)
	cutoff := time.Now().Add(-duration).Unix()
	out := make([]Point, 0, len(points))
	for _, p := range points {
		if p.T >= cutoff {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *Store) Current(id string) (Point, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	srv, ok := s.servers[id]
	if !ok {
		return Point{}, false
	}
	p := Point{T: time.Now().Unix(), TPS: 20}
	if proc := s.procs[id]; proc != nil && srv.Status == StatusRunning {
		cpu, mem := procUsage(proc)
		p.CPU = cpu
		p.MemoryMB = mem
		p.Players = srv.PlayersOnline
		srv.CPU = cpu
		srv.MemoryUsedMB = mem
		srv.TPS = 20
		srv.PlayersOnline = p.Players
		srv.UptimeSeconds = int64(time.Since(proc.started).Seconds())
	}
	s.history[id] = append(s.history[id], p)
	if len(s.history[id]) > 720 {
		s.history[id] = s.history[id][len(s.history[id])-720:]
	}
	return p, true
}

func (s *Store) Console(id string, limit int) ([]ConsoleLine, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.servers[id]; !ok {
		return nil, fmt.Errorf("server not found")
	}
	lines := s.lines[id]
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if len(lines) == 0 {
		return []ConsoleLine{}, nil
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return append([]ConsoleLine{}, lines...), nil
}

func (s *Store) NextConsole(id string) (ConsoleLine, bool) { return ConsoleLine{}, false }

func parseRange(rng string) time.Duration {
	switch rng {
	case "1h":
		return time.Hour
	case "6h":
		return 6 * time.Hour
	case "24h":
		return 24 * time.Hour
	default:
		return time.Hour
	}
}

func localAddress() string {
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				ipNet, ok := addr.(*net.IPNet)
				if !ok || ipNet.IP.IsLoopback() {
					continue
				}
				if ip4 := ipNet.IP.To4(); ip4 != nil {
					return ip4.String()
				}
			}
		}
	}
	return "127.0.0.1"
}

func randomID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) Command(id, command string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.procs[id]
	if p == nil {
		return fmt.Errorf("server is not running")
	}
	_, err := io.WriteString(p.stdin, command+"\n")
	return err
}

func (s *Store) FindByJava(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, srv := range s.servers {
		if srv.JavaPath == path && srv.Status == StatusRunning {
			return true
		}
	}
	return false
}

func (s *Store) Shutdown() {
	s.mu.Lock()
	procs := make(map[string]*process, len(s.procs))
	for id, p := range s.procs {
		procs[id] = p
	}
	s.mu.Unlock()
	for _, p := range procs {
		if p.stdin != nil {
			_, _ = io.WriteString(p.stdin, "stop\n")
		}
	}
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		remaining := len(s.procs)
		s.mu.Unlock()
		if remaining == 0 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.mu.Lock()
	for _, p := range s.procs {
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
	}
	s.mu.Unlock()
}
