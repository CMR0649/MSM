package server

import (
	"net/http"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/cores"
	"github.com/CMR0649/MSM/internal/java"
)

func (a *App) handleMinecraftVersions(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("type")
	list, err := cores.MinecraftVersions(r.Context(), cores.SourceFromString(a.cfg.DownloadSource), kind)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "versions_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": list})
}

func (a *App) handleCoreVersions(w http.ResponseWriter, r *http.Request) {
	core := r.URL.Query().Get("core")
	mc := r.URL.Query().Get("mc")
	if core == "" || mc == "" {
		writeErr(w, http.StatusBadRequest, "missing_params", "缺少核心或 Minecraft 版本")
		return
	}
	list, err := cores.LoaderVersions(r.Context(), cores.SourceFromString(a.cfg.DownloadSource), core, mc)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "versions_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": list})
}

func (a *App) handleProxy(w http.ResponseWriter, r *http.Request) {
	var req config.Proxy
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Type == "" {
		req.Type = "http"
	}
	if req.Port == 0 {
		req.Port = 80
	}
	if err := req.Validate(); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_proxy", err.Error())
		return
	}
	if err := cores.SetProxy(req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_proxy", err.Error())
		return
	}
	if err := java.SetProxy(req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_proxy", err.Error())
		return
	}
	a.cfg.Proxy = req
	if err := a.cfg.Save(a.cfgPath); err != nil {
		writeErr(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proxy": req, "restartRequired": false})
}

func (a *App) handleDownloadSource(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Source string `json:"source"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Source != "official" && req.Source != "bmcl" {
		writeErr(w, http.StatusBadRequest, "invalid_source", "未知下载源")
		return
	}
	a.cfg.DownloadSource = req.Source
	if err := a.cfg.Save(a.cfgPath); err != nil {
		writeErr(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"source": req.Source})
}
