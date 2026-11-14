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
	"strings"
	"time"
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
}

type Result struct {
	CoreVersion string
	Launcher    string
}

var httpClient = &http.Client{Timeout: 0}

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
}

func get(ctx context.Context, url string) ([]byte, error) {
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

func run(ctx context.Context, dir, javaPath string, args []string, logPath string) error {
	cmd := exec.CommandContext(ctx, javaPath, args...)
	cmd.Dir = dir
	javaHome := filepath.Dir(filepath.Dir(javaPath))
	cmd.Env = append(os.Environ(), "JAVA_HOME="+javaHome, "PATH="+filepath.Dir(javaPath)+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out io.Writer = io.Discard
	if logPath != "" {
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		if logPath != "" {
			if detail := tailFile(logPath, 4096); detail != "" {
				return fmt.Errorf("%s: %w: %s", filepath.Base(javaPath), err, detail)
			}
		}
		return fmt.Errorf("%s: %w", filepath.Base(javaPath), err)
	}
	return nil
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
