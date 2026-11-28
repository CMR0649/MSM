package server

import (
	"net/http"
	"strings"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/java"
)

func (a *App) handleJavaRuntimes(w http.ResponseWriter, r *http.Request) {
	runtimes, err := a.java.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "java_scan_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"root":     a.java.Root(),
		"majors":   java.SupportedMajors(),
		"runtimes": runtimes,
	})
}

func (a *App) handleJavaScan(w http.ResponseWriter, r *http.Request) {
	runtimes, err := a.java.Scan(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "java_scan_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"root":     a.java.Root(),
		"majors":   java.SupportedMajors(),
		"runtimes": runtimes,
	})
}

func (a *App) handleJavaPick(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) || a.openJavaFile == nil {
		writeErr(w, http.StatusForbidden, "local_required", "仅桌面窗口可手动选择 Java")
		return
	}
	path, err := a.openJavaFile()
	if err != nil {
		writeErr(w, http.StatusBadRequest, "java_pick_failed", err.Error())
		return
	}
	if strings.TrimSpace(path) == "" {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}
	rt, err := a.java.AddManual(r.Context(), path)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "java_add_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"canceled": false, "runtime": rt})
}

func (a *App) handleJavaRecommend(w http.ResponseWriter, r *http.Request) {
	mc := strings.TrimSpace(r.URL.Query().Get("mc"))
	if mc == "" {
		writeErr(w, http.StatusBadRequest, "missing_version", "缺少 Minecraft 版本")
		return
	}
	rec, err := a.java.Recommend(r.Context(), mc)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "java_version_unknown", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (a *App) handleJavaDownload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Major   int  `json:"major"`
		Replace bool `json:"replace"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := a.java.StartDownload(req.Major, req.Replace)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "java_download_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"jobId": id})
}

func (a *App) handleJavaJob(w http.ResponseWriter, r *http.Request) {
	job, ok := a.java.Job(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "下载任务不存在")
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (a *App) handleJavaCancel(w http.ResponseWriter, r *http.Request) {
	if !a.java.CancelDownload(r.PathValue("id")) {
		writeErr(w, http.StatusNotFound, "not_found", "下载任务不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"canceling": true})
}

func (a *App) handleJavaDisabled(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Disabled bool `json:"disabled"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if _, err := a.java.List(r.Context()); err != nil {
		writeErr(w, http.StatusInternalServerError, "java_scan_failed", err.Error())
		return
	}
	if err := a.java.SetDisabled(r.PathValue("id"), req.Disabled); err != nil {
		writeErr(w, http.StatusBadRequest, "java_update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"disabled": req.Disabled})
}

func (a *App) handleJavaDelete(w http.ResponseWriter, r *http.Request) {
	runtimes, err := a.java.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "java_scan_failed", err.Error())
		return
	}
	var target *java.Runtime
	for i := range runtimes {
		if runtimes[i].ID == r.PathValue("id") {
			target = &runtimes[i]
			break
		}
	}
	if target == nil {
		writeErr(w, http.StatusNotFound, "not_found", "Java 运行时不存在")
		return
	}
	for _, srv := range a.store.List() {
		if srv.JavaPath == target.Path && srv.Status == "running" {
			writeErr(w, http.StatusConflict, "java_in_use", "该 Java 正在被运行中的服务器使用")
			return
		}
	}
	if target.Source == java.SourceManual {
		if err := a.java.RemoveManual(r.PathValue("id")); err != nil {
			writeErr(w, http.StatusBadRequest, "java_delete_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
		return
	}
	if err := a.java.Delete(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusBadRequest, "java_delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
