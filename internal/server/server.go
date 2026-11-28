package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/cores"
	"github.com/CMR0649/MSM/internal/java"
	"github.com/CMR0649/MSM/internal/mock"
	"github.com/CMR0649/MSM/internal/web"
)

type App struct {
	cfg     *config.Config
	cfgPath string
	auth    *auth.Manager
	java    *java.Manager
	store   *mock.Store
	hub     *hub
	shell   string
	devURL  string

	localMu      sync.Mutex
	localTokens  map[string]time.Time
	openExternal func(string) error
	openJavaFile func() (string, error)

	webMu     sync.Mutex
	webLn     net.Listener
	webCancel context.CancelFunc

	installMu sync.Mutex
	installs  map[string]context.CancelFunc
}

func New(cfg *config.Config, cfgPath, shell, devURL string) *App {
	a := &App{
		cfg:         cfg,
		cfgPath:     cfgPath,
		auth:        auth.NewManager(cfg, cfgPath),
		store:       mock.NewStore(filepath.Join(filepath.Dir(cfgPath), "servers")),
		hub:         newHub(),
		shell:       shell,
		devURL:      devURL,
		localTokens: make(map[string]time.Time),
		installs:    make(map[string]context.CancelFunc),
	}
	if err := cores.SetProxy(cfg.Proxy); err != nil {
		slog.Error("configure download proxy", "error", err)
	}
	if err := java.SetProxy(cfg.Proxy); err != nil {
		slog.Error("configure java proxy", "error", err)
	}
	a.java = java.NewManager(cfg, cfgPath, filepath.Join(filepath.Dir(cfgPath), "java"))
	a.java.SetOnProgress(func(progress java.DownloadProgress) {
		a.hub.broadcast(mock.Event{Type: "java", Data: progress})
	})
	a.store.SetOnChange(func(ev mock.Event) {
		a.hub.broadcast(ev)
	})
	return a
}

func (a *App) Shutdown()                                 { a.store.Shutdown() }
func (a *App) Auth() *auth.Manager                       { return a.auth }
func (a *App) Java() *java.Manager                       { return a.java }
func (a *App) Config() *config.Config                    { return a.cfg }
func (a *App) SetOpenExternal(fn func(string) error)     { a.openExternal = fn }
func (a *App) SetOpenJavaFile(fn func() (string, error)) { a.openJavaFile = fn }

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/meta", a.handleMeta)
	mux.HandleFunc("GET /api/v1/auth/state", a.handleAuthState)
	mux.HandleFunc("POST /api/v1/auth/setup/totp", a.handleSetupTOTP)
	mux.HandleFunc("POST /api/v1/auth/setup", a.handleSetup)
	mux.HandleFunc("POST /api/v1/auth/login", a.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", a.handleLogout)
	mux.HandleFunc("POST /api/v1/auth/configure", a.require(a.handleConfigure))
	mux.HandleFunc("POST /api/v1/auth/totp/begin", a.require(a.handleTOTPBegin))
	mux.HandleFunc("POST /api/v1/settings/web", a.handleUpdateWeb)
	mux.HandleFunc("POST /api/v1/web/reinitialize", a.handleReinitialize)
	mux.HandleFunc("POST /api/v1/system/open", a.handleOpenExternal)
	mux.HandleFunc("DELETE /api/v1/auth/sessions", a.require(a.handleClearSessions))

	mux.HandleFunc("GET /api/v1/minecraft/versions", a.require(a.handleMinecraftVersions))
	mux.HandleFunc("GET /api/v1/cores/versions", a.require(a.handleCoreVersions))
	mux.HandleFunc("POST /api/v1/settings/download", a.require(a.handleDownloadSource))
	mux.HandleFunc("POST /api/v1/settings/proxy", a.require(a.handleProxy))
	mux.HandleFunc("GET /api/v1/java/runtimes", a.require(a.handleJavaRuntimes))
	mux.HandleFunc("POST /api/v1/java/scan", a.require(a.handleJavaScan))
	mux.HandleFunc("POST /api/v1/java/manual/pick", a.handleJavaPick)
	mux.HandleFunc("GET /api/v1/java/recommend", a.require(a.handleJavaRecommend))
	mux.HandleFunc("POST /api/v1/java/download", a.require(a.handleJavaDownload))
	mux.HandleFunc("GET /api/v1/java/jobs/{id}", a.require(a.handleJavaJob))
	mux.HandleFunc("POST /api/v1/java/jobs/{id}/cancel", a.require(a.handleJavaCancel))
	mux.HandleFunc("POST /api/v1/java/{id}/disabled", a.require(a.handleJavaDisabled))
	mux.HandleFunc("DELETE /api/v1/java/{id}", a.require(a.handleJavaDelete))

	mux.HandleFunc("GET /api/v1/servers", a.require(a.handleServers))
	mux.HandleFunc("POST /api/v1/servers", a.require(a.handleCreateServer))
	mux.HandleFunc("GET /api/v1/servers/{id}", a.require(a.handleServer))
	mux.HandleFunc("GET /api/v1/servers/{id}/metrics", a.require(a.handleMetrics))
	mux.HandleFunc("GET /api/v1/servers/{id}/console", a.require(a.handleConsole))
	mux.HandleFunc("GET /api/v1/servers/{id}/settings", a.require(a.handleServerSettings))
	mux.HandleFunc("GET /api/v1/servers/{id}/logs", a.require(a.handleLogs))
	mux.HandleFunc("GET /api/v1/servers/{id}/players", a.require(a.handlePlayers))
	mux.HandleFunc("POST /api/v1/servers/{id}/players/action", a.require(a.handlePlayerAction))
	mux.HandleFunc("GET /api/v1/servers/{id}/files", a.require(a.handleFiles))
	mux.HandleFunc("GET /api/v1/servers/{id}/files/download", a.require(a.handleDownloadFile))
	mux.HandleFunc("DELETE /api/v1/servers/{id}", a.require(a.handleDeleteServer))
	mux.HandleFunc("POST /api/v1/servers/{id}/open-folder", a.require(a.handleOpenFolder))
	mux.HandleFunc("GET /api/v1/servers/{id}/export", a.require(a.handleExport))
	mux.HandleFunc("POST /api/v1/servers/import", a.require(a.handleImportServer))
	mux.HandleFunc("POST /api/v1/installs/{id}/cancel", a.require(a.handleCancelInstall))
	mux.HandleFunc("GET /api/v1/servers/{id}/backups", a.require(a.handleBackups))
	mux.HandleFunc("POST /api/v1/servers/{id}/backups", a.require(a.handleCreateBackup))
	mux.HandleFunc("POST /api/v1/servers/{id}/backups/restore", a.require(a.handleRestoreBackup))
	mux.HandleFunc("DELETE /api/v1/servers/{id}/backups", a.require(a.handleDeleteBackup))
	mux.HandleFunc("POST /api/v1/servers/{id}/files/create", a.require(a.handleCreatePath))
	mux.HandleFunc("POST /api/v1/servers/{id}/files/upload", a.require(a.handleUploadFiles))
	mux.HandleFunc("DELETE /api/v1/servers/{id}/files", a.require(a.handleDeleteFile))
	mux.HandleFunc("GET /api/v1/servers/{id}/mods", a.require(a.handleMods))
	mux.HandleFunc("POST /api/v1/servers/{id}/mods/upload", a.require(a.handleUploadMods))
	mux.HandleFunc("POST /api/v1/servers/{id}/mods/toggle", a.require(a.handleToggleMod))
	mux.HandleFunc("DELETE /api/v1/servers/{id}/mods", a.require(a.handleDeleteMod))
	mux.HandleFunc("GET /api/v1/servers/{id}/world", a.require(a.handleWorld))
	mux.HandleFunc("POST /api/v1/servers/{id}/world/rules", a.require(a.handleWorldRules))
	mux.HandleFunc("POST /api/v1/servers/{id}/settings", a.require(a.handleUpdateServerSettings))
	mux.HandleFunc("POST /api/v1/servers/{id}/power", a.require(a.handlePower))
	mux.HandleFunc("POST /api/v1/servers/{id}/command", a.require(a.handleCommand))

	mux.HandleFunc("GET /api/v1/ws", a.require(a.handleWS))

	mux.HandleFunc("GET /__local", a.handleLocalLogin)
	mux.HandleFunc("/", a.handleStatic)

	var h http.Handler = mux
	h = a.csrf(h)
	h = securityHeaders(h, a.devURL != "")
	h = recoverer(h)
	return h
}

func (a *App) StartBackground(ctx context.Context) {
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				for _, srv := range a.store.List() {
					if srv.Status != mock.StatusRunning {
						continue
					}
					if p, ok := a.store.Current(srv.ID); ok {
						a.hub.broadcast(mock.Event{Type: "metrics", ServerID: srv.ID, Data: p})
					}
				}
			}
		}
	}()
}

func (a *App) StartWeb() error {
	a.webMu.Lock()
	defer a.webMu.Unlock()
	if a.webLn != nil {
		return nil
	}
	addr := net.JoinHostPort(a.cfg.Web.Listen, strconv.Itoa(a.cfg.Web.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.webLn = ln
	a.webCancel = cancel
	go func() {
		if err := a.Serve(ctx, ln); err != nil {
			slog.Error("web ui exited", "error", err)
		}
		cancel()
		a.webMu.Lock()
		if a.webLn == ln {
			a.webLn = nil
		}
		a.webMu.Unlock()
	}()
	return nil
}

func (a *App) StopWeb() {
	a.webMu.Lock()
	ln := a.webLn
	cancel := a.webCancel
	a.webLn = nil
	a.webCancel = nil
	a.webMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if ln != nil {
		_ = ln.Close()
	}
}

func (a *App) WebAddress() string {
	return net.JoinHostPort(a.cfg.Web.Listen, strconv.Itoa(a.cfg.Web.Port))
}

func (a *App) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) || errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

func (a *App) LocalURL(addr string) string {
	token := randToken(24)
	a.localMu.Lock()
	a.localTokens[token] = time.Now().Add(30 * time.Second)
	a.localMu.Unlock()
	return "http://" + addr + "/__local?token=" + token
}

func (a *App) redeemLocalToken(token string, r *http.Request) bool {
	if token == "" || !auth.IsLoopback(r) {
		return false
	}
	a.localMu.Lock()
	exp, ok := a.localTokens[token]
	delete(a.localTokens, token)
	a.localMu.Unlock()
	return ok && time.Now().Before(exp)
}

func (a *App) handleLocalLogin(w http.ResponseWriter, r *http.Request) {
	if !a.redeemLocalToken(r.URL.Query().Get("token"), r) {
		http.Error(w, "invalid or expired local token", http.StatusForbidden)
		return
	}
	sid := a.auth.CreateSession(true)
	http.SetCookie(w, auth.SessionCookie(sid, r.TLS != nil))
	ensureCSRFCookie(w, r)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (a *App) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, http.StatusNotFound, "not_found", "接口不存在")
		return
	}
	if a.devURL != "" {
		http.Redirect(w, r, a.devURL+r.URL.RequestURI(), http.StatusTemporaryRedirect)
		return
	}
	web.Handler().ServeHTTP(w, r)
}

func (a *App) require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := a.auth.Require(r); err != nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "需要登录")
			return
		}
		next(w, r)
	}
}

func securityHeaders(next http.Handler, dev bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if !dev {
			w.Header().Set("Content-Security-Policy",
				"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
					"img-src 'self' data:; font-src 'self'; connect-src 'self' ws: wss:; "+
					"frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			ensureCSRFCookie(w, r)
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(auth.CookieCSRF)
		header := r.Header.Get("X-MSM-CSRF")
		if err != nil || header == "" || subtle.ConstantTimeCompare([]byte(c.Value), []byte(header)) != 1 {
			writeErr(w, http.StatusForbidden, "csrf", "CSRF 校验失败，请刷新页面")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func ensureCSRFCookie(w http.ResponseWriter, r *http.Request) {
	if _, err := r.Cookie(auth.CookieCSRF); err == nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieCSRF,
		Value:    randToken(24),
		Path:     "/",
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int((12 * time.Hour).Seconds()),
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic", "path", r.URL.Path, "panic", v)
				writeErr(w, http.StatusInternalServerError, "internal", "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return false
	}
	return true
}

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
