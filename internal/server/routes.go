package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/cores"
	"github.com/CMR0649/MSM/internal/mock"
	"github.com/CMR0649/MSM/internal/version"
)

type metaResponse struct {
	Version        string       `json:"version"`
	Commit         string       `json:"commit"`
	Shell          string       `json:"shell"`
	Dev            bool         `json:"dev"`
	Auth           auth.State   `json:"auth"`
	Web            webSettings  `json:"web"`
	DownloadSource string       `json:"downloadSource"`
	Proxy          config.Proxy `json:"proxy"`
}

type webSettings struct {
	Enabled bool   `json:"enabled"`
	Listen  string `json:"listen"`
	Port    int    `json:"port"`
}

func (a *App) handleMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, metaResponse{
		Version: version.Version,
		Commit:  version.Commit,
		Shell:   a.shell,
		Dev:     a.devURL != "",
		Auth:    a.auth.State(r),
		Web: webSettings{
			Enabled: a.cfg.Web.Enabled,
			Listen:  a.cfg.Web.Listen,
			Port:    a.cfg.Web.Port,
		},
		DownloadSource: a.cfg.DownloadSource,
		Proxy:          a.cfg.Proxy,
	})
}

func (a *App) handleAuthState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) handleUpdateWeb(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusForbidden, "local_required", "远程访问只能在本地窗口修改")
		return
	}
	var req struct {
		Enabled bool   `json:"enabled"`
		Listen  string `json:"listen"`
		Port    int    `json:"port"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Port < 1 || req.Port > 65535 {
		writeErr(w, http.StatusBadRequest, "invalid_port", "端口需要在 1–65535 之间")
		return
	}
	if req.Enabled && a.cfg.Auth.Mode == config.ModeUnset {
		writeErr(w, http.StatusBadRequest, "not_initialized", "请先完成初始化")
		return
	}
	listen := strings.TrimSpace(req.Listen)
	if listen == "" {
		listen = "127.0.0.1"
	}
	previous := a.cfg.Web
	a.cfg.Web.Enabled = req.Enabled
	a.cfg.Web.Listen = listen
	a.cfg.Web.Port = req.Port
	if err := a.cfg.Save(a.cfgPath); err != nil {
		writeErr(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	a.StopWeb()
	if req.Enabled {
		if err := a.StartWeb(); err != nil {
			// Keep the persisted state in sync with the listener that actually
			// exists, and restore the previous listener when possible.
			a.cfg.Web = previous
			_ = a.cfg.Save(a.cfgPath)
			if previous.Enabled {
				_ = a.StartWeb()
			}
			writeErr(w, http.StatusBadGateway, "listen_failed", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"restartRequired": false})
}

func (a *App) handleReinitialize(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusForbidden, "local_required", "只能在本地窗口重新初始化")
		return
	}
	if err := a.auth.Reset(); err != nil {
		writeErr(w, http.StatusInternalServerError, "reset_failed", err.Error())
		return
	}
	sid := a.auth.CreateSession(true)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	ip := clientIP(r)
	if !a.auth.Allow(ip) {
		writeErr(w, http.StatusTooManyRequests, "rate_limited", "尝试次数过多，请稍后再试")
		return
	}
	if !a.auth.VerifyLogin(req.Password, req.Code) {
		writeErr(w, http.StatusUnauthorized, "invalid_credentials", "验证失败")
		return
	}
	a.auth.ResetAttempts(ip)
	sid := a.auth.CreateSession(false)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.CookieSession); err == nil {
		a.auth.DeleteSession(c.Value)
	}
	http.SetCookie(w, auth.ClearSessionCookie())
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleSetupTOTP(w http.ResponseWriter, r *http.Request) {
	if !a.setupGuard(w, r) {
		return
	}
	secret, url, err := a.auth.BeginTOTP()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "totp", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "url": url})
}

func (a *App) handleSetup(w http.ResponseWriter, r *http.Request) {
	if !a.setupGuard(w, r) {
		return
	}
	var req struct {
		Mode     string `json:"mode"`
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := a.auth.Setup(req.Mode, req.Password, req.Code); err != nil {
		writeErr(w, http.StatusBadRequest, "setup_failed", err.Error())
		return
	}
	local := auth.IsLoopback(r)
	sid := a.auth.CreateSession(local)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) setupGuard(w http.ResponseWriter, r *http.Request) bool {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusForbidden, "local_required", "初始化只能在本地窗口完成")
		return false
	}
	if !a.auth.State(r).NeedsSetup {
		writeErr(w, http.StatusConflict, "already_initialized", "已经完成初始化")
		return false
	}
	return true
}

func (a *App) handleConfigure(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusForbidden, "local_required", "只能在本地窗口修改验证方式")
		return
	}
	var req struct {
		Mode            string `json:"mode"`
		CurrentPassword string `json:"currentPassword"`
		CurrentCode     string `json:"currentCode"`
		Password        string `json:"password"`
		TOTPCode        string `json:"totpCode"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := a.auth.Configure(req.Mode, req.CurrentPassword, req.CurrentCode, req.Password, req.TOTPCode); err != nil {
		writeErr(w, http.StatusBadRequest, "configure_failed", err.Error())
		return
	}
	sid := a.auth.CreateSession(false)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) handleTOTPBegin(w http.ResponseWriter, r *http.Request) {
	if !auth.IsLoopback(r) {
		writeErr(w, http.StatusForbidden, "local_required", "只能在本地窗口修改验证方式")
		return
	}
	secret, url, err := a.auth.BeginTOTP()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "totp", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "url": url})
}

func (a *App) handleClearSessions(w http.ResponseWriter, r *http.Request) {
	a.auth.ClearSessions()
	sid := a.auth.CreateSession(false)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	writeJSON(w, http.StatusOK, a.auth.State(r))
}

func (a *App) handleServers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"servers": a.store.List()})
}

func (a *App) handleServer(w http.ResponseWriter, r *http.Request) {
	srv, ok := a.store.Get(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "服务器不存在")
		return
	}
	writeJSON(w, http.StatusOK, srv)
}

func (a *App) handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Core        string `json:"core"`
		CoreVersion string `json:"coreVersion"`
		Version     string `json:"version"`
		Port        int    `json:"port"`
		MemoryMB    int    `json:"memoryMB"`
		JavaPath    string `json:"javaPath"`
		AcceptEULA  bool   `json:"acceptEula"`
		InstallID   string `json:"installId"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if !req.AcceptEULA {
		writeErr(w, http.StatusBadRequest, "eula_required", "请先接受 Minecraft EULA")
		return
	}
	if strings.TrimSpace(req.Version) == "" {
		req.Version = "1.21.4"
	}
	javaPath := strings.TrimSpace(req.JavaPath)
	javaVersion := ""
	requiredMajor, mapErr := a.java.RequiredMajor(r.Context(), req.Version)
	if mapErr != nil {
		writeErr(w, http.StatusBadRequest, "java_version_unknown", mapErr.Error())
		return
	}
	if javaPath != "" {
		if _, err := a.java.List(r.Context()); err != nil {
			writeErr(w, http.StatusInternalServerError, "java_scan_failed", err.Error())
			return
		}
		rt, err := a.java.FindByPath(javaPath)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "java_not_found", "Java 运行时不存在")
			return
		}
		if rt.Disabled {
			writeErr(w, http.StatusBadRequest, "java_disabled", "Java 运行时已被禁用")
			return
		}
		if rt.Major != requiredMajor {
			writeErr(w, http.StatusBadRequest, "java_mismatch", "Java 版本与 Minecraft 版本不匹配")
			return
		}
		javaVersion = rt.Version
	} else {
		rec, err := a.java.Recommend(r.Context(), req.Version)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "java_version_unknown", err.Error())
			return
		}
		if rec.Runtime == nil {
			writeErr(w, http.StatusBadRequest, "java_required", "请先下载或启用 Java "+strconv.Itoa(rec.RequiredMajor))
			return
		}
		javaPath = rec.Runtime.Path
		javaVersion = rec.Runtime.Version
	}
	installID := strings.TrimSpace(req.InstallID)
	if installID == "" {
		installID = fmt.Sprintf("install-%d", time.Now().UnixNano())
	}
	logLine := func(line string) {
		a.hub.broadcast(mock.Event{Type: "install", Data: map[string]string{
			"installId": installID,
			"line":      line,
		}})
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	a.installMu.Lock()
	a.installs[installID] = cancel
	a.installMu.Unlock()
	defer func() {
		a.installMu.Lock()
		delete(a.installs, installID)
		a.installMu.Unlock()
	}()
	srv, err := a.store.Create(ctx, mock.CreateRequest{
		Name: req.Name, Core: req.Core, CoreVersion: req.CoreVersion, Version: req.Version,
		Port: req.Port, MemoryMB: req.MemoryMB, JavaPath: javaPath, JavaVersion: javaVersion,
		AcceptEULA: req.AcceptEULA, Source: cores.SourceFromString(a.cfg.DownloadSource),
		Log: logLine,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, srv)
}

func (a *App) handleCancelInstall(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.installMu.Lock()
	cancel := a.installs[id]
	a.installMu.Unlock()
	if cancel == nil {
		writeJSON(w, http.StatusOK, map[string]bool{"canceling": false})
		return
	}
	cancel()
	writeJSON(w, http.StatusOK, map[string]bool{"canceling": true})
}

func (a *App) handleOpenExternal(w http.ResponseWriter, r *http.Request) {
	if a.shell != "desktop" || a.openExternal == nil || !auth.IsLoopback(r) {
		writeErr(w, http.StatusNotFound, "not_available", "仅本地窗口可用")
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	const github = "https://github.com/CMR0649/MSM"
	const aegis = "https://github.com/beemdevelopment/Aegis/releases"
	if req.URL != github && req.URL != aegis {
		writeErr(w, http.StatusBadRequest, "invalid_url", "不允许的地址")
		return
	}
	if err := a.openExternal(req.URL); err != nil {
		writeErr(w, http.StatusInternalServerError, "open_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handlePower(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	srv, err := a.store.Power(r.PathValue("id"), req.Action)
	if err != nil {
		writeErr(w, http.StatusConflict, "power_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, srv)
}

func (a *App) handleCommand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Command string `json:"command"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Command) == "" {
		writeErr(w, http.StatusBadRequest, "empty_command", "命令不能为空")
		return
	}
	if err := a.store.Command(r.PathValue("id"), req.Command); err != nil {
		writeErr(w, http.StatusConflict, "command_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleMetrics(w http.ResponseWriter, r *http.Request) {
	rng := r.URL.Query().Get("range")
	points, err := a.store.Metrics(r.PathValue("id"), rng)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "服务器不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"range": rng, "points": points})
}

func (a *App) handleConsole(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	lines, err := a.store.Console(r.PathValue("id"), limit)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "服务器不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": lines})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
