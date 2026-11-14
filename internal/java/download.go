package java

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type DownloadProgress struct {
	JobID      string `json:"jobId"`
	Major      int    `json:"major"`
	Phase      string `json:"phase"`
	Downloaded int64  `json:"downloaded"`
	Total      int64  `json:"total"`
	Error      string `json:"error,omitempty"`
}

type DownloadJob struct {
	ID         string    `json:"id"`
	Major      int       `json:"major"`
	Phase      string    `json:"phase"`
	Downloaded int64     `json:"downloaded"`
	Total      int64     `json:"total"`
	Error      string    `json:"error,omitempty"`
	Done       bool      `json:"done"`
	StartedAt  time.Time `json:"startedAt"`
	cancel     context.CancelFunc
}

func SupportedMajors() []int {
	return append([]int(nil), supportedMajors...)
}

func (m *Manager) StartDownload(major int, replace bool) (string, error) {
	if !containsMajor(supportedMajors, major) {
		return "", fmt.Errorf("unsupported Java major: %d", major)
	}
	m.mu.Lock()
	if m.jobs == nil {
		m.jobs = make(map[string]*DownloadJob)
	}
	for _, job := range m.jobs {
		if job.Major == major && !job.Done {
			m.mu.Unlock()
			return "", fmt.Errorf("Java %d download already running", major)
		}
	}
	target := filepath.Join(m.javaRoot, fmt.Sprintf("J%d", major))
	if _, err := os.Stat(javaBin(target)); err == nil && !replace {
		m.mu.Unlock()
		return "", fmt.Errorf("Java %d already installed", major)
	}
	id := randomJobID()
	ctx, cancel := context.WithCancel(context.Background())
	job := &DownloadJob{
		ID:        id,
		Major:     major,
		Phase:     "resolving",
		StartedAt: time.Now(),
		cancel:    cancel,
	}
	m.jobs[id] = job
	m.mu.Unlock()

	m.emitProgress(DownloadProgress{JobID: id, Major: major, Phase: "resolving"})
	go m.runDownload(ctx, job, replace)
	return id, nil
}

func (m *Manager) Job(id string) (*DownloadJob, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return nil, false
	}
	copy := *job
	copy.cancel = nil
	return &copy, true
}

func (m *Manager) CancelDownload(id string) bool {
	m.mu.Lock()
	job, ok := m.jobs[id]
	m.mu.Unlock()
	if !ok || job.cancel == nil {
		return false
	}
	job.cancel()
	return true
}

func (m *Manager) emitProgress(progress DownloadProgress) {
	m.mu.Lock()
	fn := m.onProgress
	m.mu.Unlock()
	if fn != nil {
		fn(progress)
	}
}

func (m *Manager) updateJob(id string, update func(*DownloadJob)) {
	m.mu.Lock()
	if job, ok := m.jobs[id]; ok {
		update(job)
	}
	m.mu.Unlock()
}

func (m *Manager) runDownload(ctx context.Context, job *DownloadJob, replace bool) {
	target := filepath.Join(m.javaRoot, fmt.Sprintf("J%d", job.Major))
	tempRoot := filepath.Join(m.javaRoot, ".tmp-"+job.ID)
	fail := func(err error) {
		m.updateJob(job.ID, func(j *DownloadJob) {
			j.Phase = "error"
			j.Error = err.Error()
			j.Done = true
		})
		m.emitProgress(DownloadProgress{JobID: job.ID, Major: job.Major, Phase: "error", Error: err.Error()})
		_ = os.RemoveAll(tempRoot)
	}
	defer func() {
		m.mu.Lock()
		done := job.Done
		m.mu.Unlock()
		if !done {
			_ = os.RemoveAll(tempRoot)
		}
	}()

	if err := os.MkdirAll(tempRoot, 0o755); err != nil {
		fail(err)
		return
	}
	zulu := newZuluClient()
	pkg, err := zulu.latest(ctx, job.Major)
	if err != nil {
		fail(err)
		return
	}
	archiveType := pkg.ArchiveType
	if archiveType == "" {
		archiveType = "tar.gz"
		if strings.EqualFold(filepath.Ext(pkg.Name), ".zip") {
			archiveType = "zip"
		}
	}
	archivePath := filepath.Join(tempRoot, "archive."+archiveType)
	total := pkg.Size
	m.updateJob(job.ID, func(j *DownloadJob) { j.Phase = "downloading"; j.Total = total })
	m.emitProgress(DownloadProgress{JobID: job.ID, Major: job.Major, Phase: "downloading", Total: total})
	if err := m.downloadFile(ctx, job.ID, job.Major, pkg, archivePath); err != nil {
		fail(err)
		return
	}

	m.updateJob(job.ID, func(j *DownloadJob) { j.Phase = "extracting" })
	m.emitProgress(DownloadProgress{JobID: job.ID, Major: job.Major, Phase: "extracting", Downloaded: total, Total: total})
	extractDir := filepath.Join(tempRoot, "extract")
	if err := extractArchive(archivePath, extractDir, archiveType); err != nil {
		fail(err)
		return
	}
	root, err := findJavaHome(extractDir)
	if err != nil {
		fail(err)
		return
	}

	m.updateJob(job.ID, func(j *DownloadJob) { j.Phase = "installing" })
	m.emitProgress(DownloadProgress{JobID: job.ID, Major: job.Major, Phase: "installing", Downloaded: total, Total: total})
	if err := installDirectory(root, target, replace, job.ID); err != nil {
		fail(err)
		return
	}

	m.mu.Lock()
	m.scanned = false
	job.Done = true
	job.Phase = "done"
	m.mu.Unlock()
	m.emitProgress(DownloadProgress{JobID: job.ID, Major: job.Major, Phase: "done", Downloaded: total, Total: total})
	_ = os.RemoveAll(tempRoot)
}

func (m *Manager) downloadFile(ctx context.Context, jobID string, major int, pkg *zuluPackage, dest string) error {
	u, err := url.Parse(pkg.URL)
	host := ""
	if err == nil {
		host = strings.ToLower(u.Hostname())
	}
	if err != nil || u.Scheme != "https" || (host != "azul.com" && !strings.HasSuffix(host, ".azul.com")) {
		return fmt.Errorf("invalid download host")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pkg.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MSM")
	client := &http.Client{Transport: dynamicTransport{}}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", res.Status)
	}
	total := pkg.Size
	if res.ContentLength > 0 {
		total = res.ContentLength
	}
	file, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	buf := make([]byte, 256*1024)
	var done int64
	lastEmit := time.Now()
	for {
		n, readErr := res.Body.Read(buf)
		if n > 0 {
			if _, err := file.Write(buf[:n]); err != nil {
				file.Close()
				return err
			}
			_, _ = hash.Write(buf[:n])
			done += int64(n)
			if time.Since(lastEmit) > 250*time.Millisecond {
				lastEmit = time.Now()
				m.updateJob(jobID, func(j *DownloadJob) {
					j.Downloaded = done
					j.Total = total
				})
				m.emitProgress(DownloadProgress{JobID: jobID, Major: major, Phase: "downloading", Downloaded: done, Total: total})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			file.Close()
			return readErr
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(sum, pkg.SHA256) {
		return fmt.Errorf("checksum mismatch: got %s", sum)
	}
	return nil
}

func installDirectory(src, target string, replace bool, id string) error {
	if _, err := os.Stat(target); err == nil {
		if !replace {
			return fmt.Errorf("target already exists: %s", target)
		}
		backup := target + ".old-" + id
		if err := os.Rename(target, backup); err != nil {
			return err
		}
		if err := os.Rename(src, target); err != nil {
			_ = os.Rename(backup, target)
			return err
		}
		_ = os.RemoveAll(backup)
		return nil
	}
	return os.Rename(src, target)
}

func findJavaHome(dir string) (string, error) {
	var found string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if found != "" {
			return nil
		}
		if d.IsDir() {
			if path != dir && strings.Count(strings.TrimPrefix(path, dir), string(filepath.Separator)) > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		if (d.Name() == "java" || d.Name() == "java.exe") && filepath.Base(filepath.Dir(path)) == "bin" {
			found = filepath.Dir(filepath.Dir(path))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("no Java binary in archive")
	}
	return found, nil
}

func extractArchive(archive, dest, archiveType string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	if archiveType == "zip" {
		return extractZip(archive, dest)
	}
	return extractTarGz(archive, dest)
}

func extractTarGz(archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target, err := safeJoin(dest, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(hdr.Mode) & 0o777
			if mode == 0 {
				mode = 0o644
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				return err
			}
			n, err := io.Copy(out, io.LimitReader(tr, 2<<30))
			out.Close()
			if err != nil {
				return err
			}
			total += n
			if total > 4<<30 {
				return fmt.Errorf("archive too large")
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := safeSymlink(dest, target, hdr.Linkname); err != nil {
				return err
			}
		}
	}
}

func extractZip(archive, dest string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	var total int64
	for _, f := range zr.File {
		target, err := safeJoin(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode() & 0o777
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			rc.Close()
			return err
		}
		n, err := io.Copy(out, io.LimitReader(rc, 2<<30))
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
		total += n
		if total > 4<<30 {
			return fmt.Errorf("archive too large")
		}
	}
	return nil
}

func safeJoin(root, name string) (string, error) {
	clean := filepath.Clean(name)
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean == ".." {
		return "", fmt.Errorf("invalid archive path: %s", name)
	}
	target := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, target)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("archive path escapes root: %s", name)
	}
	return target, nil
}

func safeSymlink(root, target, link string) error {
	if filepath.IsAbs(link) {
		return fmt.Errorf("absolute symlink: %s", link)
	}
	resolved := filepath.Join(filepath.Dir(target), link)
	rel, err := filepath.Rel(root, resolved)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return fmt.Errorf("symlink escapes root: %s", link)
	}
	if _, err := os.Lstat(target); err == nil {
		_ = os.Remove(target)
	}
	return os.Symlink(link, target)
}

func containsMajor(list []int, major int) bool {
	for _, item := range list {
		if item == major {
			return true
		}
	}
	return false
}

func randomJobID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
