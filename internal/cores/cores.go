package cores

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/winproc"
)

type Progress struct {
	Phase      string
	Downloaded int64
	Total      int64
	Message    string
}

type Request struct {
	Core        string
	MCVersion   string
	CoreVersion string
	Dir         string
	JavaPath    string
	Source      Source
	Progress    func(Progress)
	Log         func(string)
}

type Result struct {
	CoreVersion string
	Launcher    string
}

var httpClient = &http.Client{Timeout: 0, Transport: dynamicTransport{}}
var activeProxy config.Proxy
var proxyMu sync.RWMutex
var proxyTransport atomic.Value

type dynamicTransport struct{}

func (dynamicTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	transport, _ := proxyTransport.Load().(http.RoundTripper)
	if transport == nil {
		transport = http.DefaultTransport
	}
	return transport.RoundTrip(req)
}

func init() {
	proxyTransport.Store(http.DefaultTransport)
}

func SetProxy(proxy config.Proxy) error {
	transport, err := proxy.Transport()
	if err != nil {
		return err
	}
	proxyMu.Lock()
	activeProxy = proxy
	proxyMu.Unlock()
	proxyTransport.Store(transport)
	return nil
}

func currentProxy() config.Proxy {
	proxyMu.RLock()
	defer proxyMu.RUnlock()
	return activeProxy
}

func Install(ctx context.Context, req Request) (Result, error) {
	if err := os.MkdirAll(req.Dir, 0o755); err != nil {
		return Result{}, err
	}
	switch strings.ToLower(req.Core) {
	case "vanilla", "snapshot":
		return installVanilla(ctx, req)
	case "paper":
		return installPaper(ctx, req)
	case "purpur":
		return installPurpur(ctx, req)
	case "fabric":
		return installFabric(ctx, req)
	case "quilt":
		return installQuilt(ctx, req)
	case "forge":
		return installForge(ctx, req)
	case "neoforge":
		return installNeoForge(ctx, req)
	case "spigot":
		return installSpigot(ctx, req)
	default:
		return Result{}, fmt.Errorf("unsupported core: %s", req.Core)
	}
}

func report(req Request, p Progress) {
	if req.Progress != nil {
		req.Progress(p)
	}
	if req.Log != nil {
		switch p.Phase {
		case "downloading":
			if p.Message != "" {
				req.Log(p.Message)
			}
		case "installing":
			if p.Message != "" {
				req.Log(p.Message)
			}
		}
	}
}

func get(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		b, err := getOnce(ctx, url)
		if err == nil {
			return b, nil
		}
		last = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * time.Second):
		}
	}
	return nil, last
}

func getOnce(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "MSM")
	res, err := httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 16<<20))
}

func getJSON(ctx context.Context, url string, out any) error {
	b, err := get(ctx, url)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func download(ctx context.Context, url, dest, sha256sum, sha1sum string, req Request) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if err := downloadOnce(ctx, url, dest, sha256sum, sha1sum, req); err == nil {
			return nil
		} else {
			last = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * time.Second):
		}
	}
	return last
}

func downloadOnce(ctx context.Context, url, dest, sha256sum, sha1sum string, req Request) error {
	if req.Log != nil {
		req.Log("下载 " + filepath.Base(dest))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "MSM")
	res, err := httpClient.Do(request)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, res.Status)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	hash := newSHA256()
	hash1 := newSHA1()
	total := res.ContentLength
	var done int64
	buf := make([]byte, 256*1024)
	last := time.Now()
	for {
		n, readErr := res.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return err
			}
			hash.Write(buf[:n])
			hash1.Write(buf[:n])
			done += int64(n)
			if time.Since(last) > 300*time.Millisecond {
				last = time.Now()
				report(req, Progress{Phase: "downloading", Downloaded: done, Total: total})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			f.Close()
			return readErr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if sha256sum != "" && !strings.EqualFold(hash.Sum(), sha256sum) {
		_ = os.Remove(tmp)
		return fmt.Errorf("checksum mismatch for %s", filepath.Base(dest))
	}
	if sha1sum != "" && !strings.EqualFold(hash1.Sum(), sha1sum) {
		_ = os.Remove(tmp)
		return fmt.Errorf("checksum mismatch for %s", filepath.Base(dest))
	}
	return os.Rename(tmp, dest)
}

func run(ctx context.Context, dir, javaPath string, args []string, logPath string, logFn func(string)) error {
	proxyArgs := proxyJavaArgs(currentProxy())
	args = append(proxyArgs, args...)
	cmd := exec.CommandContext(ctx, javaPath, args...)
	winproc.Hide(cmd)
	cmd.Dir = dir
	javaHome := filepath.Dir(filepath.Dir(javaPath))
	env := append(os.Environ(), "JAVA_HOME="+javaHome, "PATH="+filepath.Dir(javaPath)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if len(proxyArgs) > 0 {
		env = append(env, "JAVA_TOOL_OPTIONS="+strings.Join(proxyArgs, " "))
	}
	cmd.Env = env
	var out io.Writer = io.Discard
	if logPath != "" {
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	logger := &lineLogger{fn: logFn}
	cmd.Stdout = io.MultiWriter(out, logger)
	cmd.Stderr = io.MultiWriter(out, logger)
	err := cmd.Run()
	logger.Flush()
	if err != nil {
		if logPath != "" {
			if detail := tailFile(logPath, 4096); detail != "" {
				return fmt.Errorf("%s: %w: %s", filepath.Base(javaPath), err, detail)
			}
		}
		return fmt.Errorf("%s: %w", filepath.Base(javaPath), err)
	}
	return nil
}

type lineLogger struct {
	mu  sync.Mutex
	buf []byte
	fn  func(string)
}

func (l *lineLogger) Write(p []byte) (int, error) {
	if l.fn == nil {
		return len(p), nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, p...)
	for {
		idx := strings.IndexByte(string(l.buf), '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimSpace(string(l.buf[:idx]))
		l.buf = l.buf[idx+1:]
		if line != "" {
			l.fn(line)
		}
	}
	return len(p), nil
}

func (l *lineLogger) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	line := strings.TrimSpace(string(l.buf))
	l.buf = nil
	if line != "" && l.fn != nil {
		l.fn(line)
	}
}

func tailFile(path string, limit int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	offset := info.Size() - limit
	if offset < 0 {
		offset = 0
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return ""
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func findFile(dir, pattern string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no file matching %s", pattern)
	}
	return matches[0], nil
}

func proxyJavaArgs(proxy config.Proxy) []string {
	if !proxy.Enabled {
		return nil
	}
	host := strings.TrimSpace(proxy.Host)
	if host == "" {
		return nil
	}
	port := strconv.Itoa(proxy.Port)
	if proxy.Type == "socks5" {
		return []string{
			"-DsocksProxyHost=" + host,
			"-DsocksProxyPort=" + port,
			"-Djava.net.useSystemProxies=false",
		}
	}
	return []string{
		"-Dhttp.proxyHost=" + host,
		"-Dhttp.proxyPort=" + port,
		"-Dhttps.proxyHost=" + host,
		"-Dhttps.proxyPort=" + port,
		"-Djava.net.useSystemProxies=false",
	}
}
