package server

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/CMR0649/MSM/internal/auth"
)

func (a *App) handleLogs(w http.ResponseWriter, r *http.Request) {
	limit := 500
	if v := r.URL.Query().Get("limit"); v != "" {
		fmt.Sscanf(v, "%d", &limit)
	}
	lines, err := a.store.Logs(r.PathValue("id"), limit)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path":  "logs/latest.log",
		"lines": lines,
	})
}

func (a *App) handleFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := a.store.Files(r.PathValue("id"), r.URL.Query().Get("path"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "files_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (a *App) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
	path, err := a.store.FilePath(r.PathValue("id"), r.URL.Query().Get("path"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file_failed", err.Error())
		return
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		writeErr(w, http.StatusNotFound, "not_found", "文件不存在")
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(path)+"\"")
	http.ServeFile(w, r, path)
}

func (a *App) handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	if err := a.store.Delete(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (a *App) handleOpenFolder(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusNotFound, "not_available", "仅本地窗口可用")
		return
	}
	dir, err := a.store.Dir(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	if rel := r.URL.Query().Get("path"); rel != "" {
		dir, err = a.store.FilePath(r.PathValue("id"), rel)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_path", err.Error())
			return
		}
		info, statErr := os.Stat(dir)
		if statErr != nil || !info.IsDir() {
			writeErr(w, http.StatusNotFound, "not_found", "文件夹不存在")
			return
		}
	}
	if err := openFolder(dir); err != nil {
		writeErr(w, http.StatusInternalServerError, "open_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func openFolder(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

func (a *App) handleExport(w http.ResponseWriter, r *http.Request) {
	dir, err := a.store.Dir(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	name := "server"
	if srv, ok := a.store.Get(r.PathValue("id")); ok {
		name = sanitizeFilename(srv.Name)
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"-server.zip\"")
	zw := zip.NewWriter(w)
	defer zw.Close()
	if srv, ok := a.store.Get(r.PathValue("id")); ok {
		manifest, _ := json.MarshalIndent(map[string]any{
			"name": srv.Name, "core": srv.Core, "coreVersion": srv.CoreVersion,
			"version": srv.Version, "port": srv.Port, "memoryMB": srv.MemoryLimitMB,
			"motd": srv.Motd, "launcher": srv.Launcher, "javaVersion": srv.JavaVersion,
		}, "", "  ")
		if header, err := zw.Create("msm-server.json"); err == nil {
			_, _ = header.Write(manifest)
		}
	}
	skip := map[string]bool{
		"world": true, "world_nether": true, "world_the_end": true,
		"logs": true, "crash-reports": true, "cache": true, ".tmp": true,
		"backup": true, "msm-server.json": true,
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if skip[rel] || skip[d.Name()] || strings.HasSuffix(d.Name(), "-backup") {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = rel
		header.Method = zip.Deflate
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(writer, file)
		file.Close()
		return copyErr
	})
	if err != nil {
		return
	}
}

func sanitizeFilename(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "/", "_")
	value = strings.ReplaceAll(value, "\\", "_")
	if value == "" {
		return "server"
	}
	return value
}

func (a *App) handleCreatePath(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
		Dir  bool   `json:"dir"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		writeErr(w, http.StatusBadRequest, "invalid_name", "名称不能包含路径分隔符")
		return
	}
	rel := strings.Trim(strings.TrimSpace(req.Path)+"/"+name, "/")
	if err := a.store.CreatePath(r.PathValue("id"), rel, req.Dir); err != nil {
		writeErr(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleUploadFiles(w http.ResponseWriter, r *http.Request) {
	a.handleUpload(w, r, r.URL.Query().Get("path"), false)
}

func (a *App) handleUploadMods(w http.ResponseWriter, r *http.Request) {
	a.handleUpload(w, r, "mods", true)
}

func (a *App) handleUpload(w http.ResponseWriter, r *http.Request, rel string, mods bool) {
	if err := r.ParseMultipartForm(128 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "upload_failed", "上传内容无效")
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeErr(w, http.StatusBadRequest, "upload_failed", "没有文件")
		return
	}
	for _, header := range files {
		file, err := header.Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "upload_failed", err.Error())
			return
		}
		if mods {
			err = a.store.SaveMod(r.PathValue("id"), header.Filename, file)
		} else {
			err = a.store.SaveFile(r.PathValue("id"), rel, header.Filename, file)
		}
		file.Close()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "upload_failed", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"uploaded": len(files)})
}

func (a *App) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeletePath(r.PathValue("id"), r.URL.Query().Get("path")); err != nil {
		writeErr(w, http.StatusBadRequest, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleMods(w http.ResponseWriter, r *http.Request) {
	mods, err := a.store.Mods(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "mods_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mods": mods})
}

func (a *App) handleToggleMod(w http.ResponseWriter, r *http.Request) {
	var req struct {
		File string `json:"file"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := a.store.ToggleMod(r.PathValue("id"), req.File); err != nil {
		writeErr(w, http.StatusBadRequest, "mods_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleDeleteMod(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteMod(r.PathValue("id"), r.URL.Query().Get("file")); err != nil {
		writeErr(w, http.StatusBadRequest, "mods_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
