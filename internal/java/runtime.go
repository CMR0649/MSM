package java

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/winproc"
)

const (
	SourceManaged = "managed"
	SourceSystem  = "system"
	SourceManual  = "manual"
)

var supportedMajors = []int{8, 16, 17, 21, 25}

type Runtime struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Version  string `json:"version"`
	Major    int    `json:"major"`
	LTS      bool   `json:"lts"`
	Vendor   string `json:"vendor"`
	Arch     string `json:"arch"`
	Path     string `json:"path"`
	Home     string `json:"home"`
	Source   string `json:"source"`
	Managed  bool   `json:"managed"`
	Disabled bool   `json:"disabled"`
}

type Recommendation struct {
	MCVersion       string   `json:"mcVersion"`
	RequiredMajor   int      `json:"requiredMajor"`
	Runtime         *Runtime `json:"runtime,omitempty"`
	DisabledRuntime *Runtime `json:"disabledRuntime,omitempty"`
}

type Manager struct {
	mu       sync.Mutex
	cfg      *config.Config
	cfgPath  string
	javaRoot string
	resolver *versionResolver

	runtimes []Runtime
	scanned  bool

	jobs       map[string]*DownloadJob
	onProgress func(DownloadProgress)
}

func NewManager(cfg *config.Config, cfgPath, javaRoot string) *Manager {
	return &Manager{
		cfg:      cfg,
		cfgPath:  cfgPath,
		javaRoot: javaRoot,
		resolver: newVersionResolver(),
		jobs:     make(map[string]*DownloadJob),
	}
}

func (m *Manager) Root() string { return m.javaRoot }

func (m *Manager) SetOnProgress(fn func(DownloadProgress)) {
	m.mu.Lock()
	m.onProgress = fn
	m.mu.Unlock()
}

func (m *Manager) List(ctx context.Context) ([]Runtime, error) {
	m.mu.Lock()
	if m.scanned {
		out := append([]Runtime(nil), m.runtimes...)
		m.mu.Unlock()
		return out, nil
	}
	m.mu.Unlock()
	return m.Scan(ctx)
}

func (m *Manager) Scan(ctx context.Context) ([]Runtime, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	runtimes := make([]Runtime, 0, 8)
	runtimes = append(runtimes, scanManaged(m.javaRoot)...)
	runtimes = append(runtimes, scanSystem(ctx, m.javaRoot)...)
	for _, path := range m.cfg.Java.Manual {
		if rt, err := inspectJava(ctx, path, SourceManual); err == nil {
			runtimes = append(runtimes, *rt)
		}
	}
	seenHomes := make(map[string]bool, len(runtimes))
	deduped := runtimes[:0]
	for _, rt := range runtimes {
		key := strings.ToLower(filepath.Clean(rt.Home))
		if seenHomes[key] {
			continue
		}
		seenHomes[key] = true
		deduped = append(deduped, rt)
	}
	runtimes = deduped

	disabled := make(map[string]bool)
	for _, id := range m.cfg.Java.Disabled {
		disabled[id] = true
	}
	for i := range runtimes {
		runtimes[i].Disabled = disabled[runtimes[i].ID]
	}
	sort.SliceStable(runtimes, func(i, j int) bool {
		if runtimes[i].Managed != runtimes[j].Managed {
			return runtimes[i].Managed
		}
		if runtimes[i].Major != runtimes[j].Major {
			return runtimes[i].Major > runtimes[j].Major
		}
		return runtimes[i].Version > runtimes[j].Version
	})
	m.runtimes = runtimes
	m.scanned = true
	return append([]Runtime(nil), runtimes...), nil
}

func (m *Manager) SetDisabled(id string, disabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	found := false
	for _, rt := range m.runtimes {
		if rt.ID == id {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("java runtime not found")
	}
	set := make(map[string]bool)
	for _, item := range m.cfg.Java.Disabled {
		set[item] = true
	}
	if disabled {
		set[id] = true
	} else {
		delete(set, id)
	}
	m.cfg.Java.Disabled = m.cfg.Java.Disabled[:0]
	for item := range set {
		m.cfg.Java.Disabled = append(m.cfg.Java.Disabled, item)
	}
	if err := m.cfg.Save(m.cfgPath); err != nil {
		return err
	}
	for i := range m.runtimes {
		if m.runtimes[i].ID == id {
			m.runtimes[i].Disabled = disabled
		}
	}
	return nil
}

func (m *Manager) AddManual(ctx context.Context, path string) (*Runtime, error) {
	rt, err := inspectJava(ctx, strings.TrimSpace(path), SourceManual)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.scanned {
		// Populate the current list so duplicates and IDs are stable.
		m.mu.Unlock()
		_, _ = m.Scan(ctx)
		m.mu.Lock()
	}
	for i := range m.runtimes {
		if strings.EqualFold(m.runtimes[i].Home, rt.Home) {
			return &m.runtimes[i], nil
		}
	}
	found := false
	for _, item := range m.cfg.Java.Manual {
		if strings.EqualFold(item, rt.Path) || strings.EqualFold(item, rt.Home) {
			found = true
			break
		}
	}
	if !found {
		m.cfg.Java.Manual = append(m.cfg.Java.Manual, rt.Path)
		if err := m.cfg.Save(m.cfgPath); err != nil {
			return nil, err
		}
	}
	m.runtimes = append(m.runtimes, *rt)
	return rt, nil
}

func (m *Manager) RemoveManual(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var target *Runtime
	for i := range m.runtimes {
		if m.runtimes[i].ID == id && m.runtimes[i].Source == SourceManual {
			target = &m.runtimes[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("manual java runtime not found")
	}
	next := m.runtimes[:0]
	for _, rt := range m.runtimes {
		if rt.ID != id {
			next = append(next, rt)
		}
	}
	m.runtimes = next
	manual := m.cfg.Java.Manual[:0]
	for _, item := range m.cfg.Java.Manual {
		if !strings.EqualFold(item, target.Path) && !strings.EqualFold(item, target.Home) {
			manual = append(manual, item)
		}
	}
	m.cfg.Java.Manual = manual
	clean := m.cfg.Java.Disabled[:0]
	for _, item := range m.cfg.Java.Disabled {
		if item != id {
			clean = append(clean, item)
		}
	}
	m.cfg.Java.Disabled = clean
	return m.cfg.Save(m.cfgPath)
}

func inspectJava(ctx context.Context, path, source string) (*Runtime, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("请选择 Java 可执行文件")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		return nil, fmt.Errorf("Java 可执行文件不存在")
	}
	props := javaProperties(ctx, abs)
	if props == nil || props["java.version"] == "" {
		return nil, fmt.Errorf("无法读取 Java 版本")
	}
	major := majorFromVersion(props["java.version"])
	if major == 0 {
		return nil, fmt.Errorf("无法识别 Java 版本")
	}
	home := props["java.home"]
	if home == "" {
		home = filepath.Dir(filepath.Dir(abs))
	}
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		home = resolved
	}
	return &Runtime{
		ID: runtimeID(source, home), Kind: javaKind(home), Version: props["java.version"],
		Major: major, LTS: isLTS(major), Vendor: props["java.vendor"],
		Arch: props["os.arch"], Path: abs, Home: home, Source: source,
	}, nil
}

func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var target *Runtime
	for i := range m.runtimes {
		if m.runtimes[i].ID == id {
			target = &m.runtimes[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("java runtime not found")
	}
	if !target.Managed {
		return fmt.Errorf("only managed runtimes can be deleted")
	}
	root, err := filepath.Abs(m.javaRoot)
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	home, err := filepath.Abs(target.Home)
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		home = resolved
	}
	rel, err := filepath.Rel(root, home)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return fmt.Errorf("refusing to delete outside java directory")
	}
	if err := os.RemoveAll(home); err != nil {
		return err
	}
	next := m.runtimes[:0]
	for _, rt := range m.runtimes {
		if rt.ID != id {
			next = append(next, rt)
		}
	}
	m.runtimes = next
	clean := m.cfg.Java.Disabled[:0]
	for _, item := range m.cfg.Java.Disabled {
		if item != id {
			clean = append(clean, item)
		}
	}
	m.cfg.Java.Disabled = clean
	if err := m.cfg.Save(m.cfgPath); err != nil {
		return err
	}
	return nil
}

func (m *Manager) Resolve(major int) (*Runtime, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.scanned {
		return nil, fmt.Errorf("java runtimes not scanned")
	}
	var fallback *Runtime
	for i := range m.runtimes {
		rt := &m.runtimes[i]
		if rt.Disabled || rt.Major != major {
			continue
		}
		if rt.Managed {
			return rt, nil
		}
		if fallback == nil {
			fallback = rt
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, fmt.Errorf("no enabled Java %d runtime", major)
}

func (m *Manager) RequiredMajor(ctx context.Context, mcVersion string) (int, error) {
	return m.resolver.RequiredMajor(ctx, mcVersion)
}

func (m *Manager) Recommend(ctx context.Context, mcVersion string) (*Recommendation, error) {
	major, err := m.RequiredMajor(ctx, mcVersion)
	if err != nil {
		return nil, err
	}
	if _, err := m.List(ctx); err != nil {
		return nil, err
	}
	rec := &Recommendation{MCVersion: mcVersion, RequiredMajor: major}
	if rt, err := m.Resolve(major); err == nil {
		rec.Runtime = rt
		return rec, nil
	}
	for i := range m.runtimes {
		rt := &m.runtimes[i]
		if rt.Major == major && rt.Disabled {
			rec.DisabledRuntime = rt
			break
		}
	}
	return rec, nil
}

func (m *Manager) FindByPath(path string) (*Runtime, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.runtimes {
		if m.runtimes[i].Path == path {
			return &m.runtimes[i], nil
		}
	}
	return nil, fmt.Errorf("java runtime not found")
}

func isLTS(major int) bool {
	switch major {
	case 8, 11, 17, 21, 25:
		return true
	}
	return false
}

func javaBin(home string) string {
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	return filepath.Join(home, "bin", name)
}

func javaKind(home string) string {
	name := "javac"
	if runtime.GOOS == "windows" {
		name = "javac.exe"
	}
	if _, err := os.Stat(filepath.Join(home, "bin", name)); err == nil {
		return "JDK"
	}
	return "JRE"
}

func runtimeID(source, home string) string {
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(home))))
	return source + ":" + hex.EncodeToString(sum[:6])
}

func scanManaged(root string) []Runtime {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []Runtime
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		home := filepath.Join(root, entry.Name())
		bin := javaBin(home)
		if _, err := os.Stat(bin); err != nil {
			continue
		}
		rt := Runtime{
			ID:      runtimeID(SourceManaged, home),
			Kind:    javaKind(home),
			Path:    bin,
			Home:    home,
			Source:  SourceManaged,
			Managed: true,
			Arch:    runtime.GOARCH,
		}
		if props := readRelease(home); props != nil {
			rt.Version = props["JAVA_VERSION"]
			rt.Vendor = props["IMPLEMENTOR"]
			if props["OS_ARCH"] != "" {
				rt.Arch = props["OS_ARCH"]
			}
		}
		if rt.Vendor == "" {
			rt.Vendor = "Zulu"
		}
		if rt.Version == "" {
			rt.Version = "unknown"
		}
		rt.Major = majorFromVersion(rt.Version)
		rt.LTS = isLTS(rt.Major)
		out = append(out, rt)
	}
	return out
}

func readRelease(home string) map[string]string {
	f, err := os.Open(filepath.Join(home, "release"))
	if err != nil {
		return nil
	}
	defer f.Close()
	out := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.Trim(strings.TrimSpace(line[eq+1:]), `"`)
		out[key] = value
	}
	return out
}

func scanSystem(ctx context.Context, javaRoot string) []Runtime {
	candidates := systemCandidates()
	seen := make(map[string]bool)
	var out []Runtime
	for _, candidate := range candidates {
		select {
		case <-ctx.Done():
			return out
		default:
		}
		path, err := exec.LookPath(candidate)
		if err != nil {
			continue
		}
		path, err = filepath.Abs(path)
		if err != nil {
			continue
		}
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			path = resolved
		}
		props := javaProperties(ctx, path)
		if props == nil {
			continue
		}
		home := props["java.home"]
		if home == "" {
			home = filepath.Dir(filepath.Dir(path))
		}
		if resolved, err := filepath.EvalSymlinks(home); err == nil {
			home = resolved
		}
		if isInside(javaRoot, home) || isInside(home, javaRoot) {
			continue
		}
		key := strings.ToLower(home)
		if seen[key] {
			continue
		}
		seen[key] = true
		if props["java.version"] == "" {
			continue
		}
		major := majorFromVersion(props["java.version"])
		if major == 0 {
			continue
		}
		out = append(out, Runtime{
			ID:      runtimeID(SourceSystem, home),
			Kind:    javaKind(home),
			Version: props["java.version"],
			Major:   major,
			LTS:     isLTS(major),
			Vendor:  props["java.vendor"],
			Arch:    props["os.arch"],
			Path:    path,
			Home:    home,
			Source:  SourceSystem,
		})
	}
	return out
}

func systemCandidates() []string {
	var out []string
	if home := os.Getenv("JAVA_HOME"); home != "" {
		out = append(out, filepath.Join(home, "bin", "java"))
	}
	out = append(out, "java")

	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "linux":
		out = append(out, filepath.Join(home, ".jdks", "*", "bin", "java"))
		out = append(out, filepath.Join(home, ".sdkman", "candidates", "java", "*", "bin", "java"))
		out = append(out, "/usr/lib/jvm/*/bin/java")
		out = append(out, "/usr/java/*/bin/java")
		out = append(out, "/opt/java/*/bin/java")
	case "darwin":
		out = append(out, "/Library/Java/JavaVirtualMachines/*/Contents/Home/bin/java")
		out = append(out, filepath.Join(home, "Library", "Java", "JavaVirtualMachines", "*", "Contents", "Home", "bin", "java"))
	case "windows":
		programFiles := os.Getenv("ProgramFiles")
		localAppData := os.Getenv("LOCALAPPDATA")
		out = append(out, filepath.Join(home, ".jdks", "*", "bin", "java.exe"))
		if programFiles != "" {
			out = append(out, filepath.Join(programFiles, "Java", "*", "bin", "java.exe"))
			out = append(out, filepath.Join(programFiles, "Eclipse Adoptium", "*", "bin", "java.exe"))
			out = append(out, filepath.Join(programFiles, "Zulu", "*", "bin", "java.exe"))
			out = append(out, filepath.Join(programFiles, "Microsoft", "jdk*", "bin", "java.exe"))
		}
		if localAppData != "" {
			out = append(out, filepath.Join(localAppData, "Programs", "Eclipse Adoptium", "*", "bin", "java.exe"))
			out = append(out, filepath.Join(localAppData, "Programs", "Microsoft", "jdk*", "bin", "java.exe"))
		}
	}

	var expanded []string
	for _, item := range out {
		if strings.ContainsAny(item, "*?[") {
			matches, _ := filepath.Glob(item)
			expanded = append(expanded, matches...)
		} else {
			expanded = append(expanded, item)
		}
	}
	return expanded
}

func javaProperties(ctx context.Context, path string) map[string]string {
	cmdCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, path, "-XshowSettings:properties", "-version")
	winproc.Hide(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil && len(output) == 0 {
		return nil
	}
	out := make(map[string]string)
	sc := bufio.NewScanner(strings.NewReader(string(output)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.TrimSpace(line[eq+1:])
		switch key {
		case "java.home", "java.version", "java.vendor", "os.arch":
			out[key] = value
		}
	}
	if out["java.version"] == "" || out["java.home"] == "" {
		return nil
	}
	return out
}

func majorFromVersion(version string) int {
	v := strings.TrimSpace(version)
	if strings.HasPrefix(v, "1.") {
		parts := strings.Split(v, ".")
		if len(parts) >= 2 {
			n, _ := strconv.Atoi(parts[1])
			return n
		}
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '.' || r == '_' || r == '-' })
	if len(parts) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(parts[0])
	return n
}

func isInside(root, path string) bool {
	root, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
