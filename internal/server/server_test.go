package server

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/config"
)

func newTestClient(t *testing.T) (*httptest.Server, *App, *http.Client) {
	t.Helper()
	cfg := config.Default()
	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return ts, app, &http.Client{Jar: jar}
}

func csrfFor(t *testing.T, jar *cookiejar.Jar, rawURL string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == "msm_csrf" {
			return cookie.Value
		}
	}
	return ""
}

func TestSetupAndServers(t *testing.T) {
	ts, app, client := newTestClient(t)

	res, err := client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"needsSetup":true`) {
		t.Fatalf("meta status=%d body=%s", res.StatusCode, body)
	}

	csrf := ""
	if jar := client.Jar.(*cookiejar.Jar); jar != nil {
		csrf = csrfFor(t, jar, ts.URL)
	}
	sid := app.Auth().CreateSession(true)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/setup", strings.NewReader(`{"mode":"none"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
	req.AddCookie(&http.Cookie{Name: auth.CookieSession, Value: sid})
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("setup status=%d", res.StatusCode)
	}

	res, err = client.Get(ts.URL + "/api/v1/servers")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("servers status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), `"survival"`) {
		t.Fatalf("servers missing mock data: %s", body)
	}
}

func TestLoopbackIsLocalWithoutAuth(t *testing.T) {
	cfg := config.Default()
	path := filepath.Join(t.TempDir(), "config.json")
	app := New(cfg, path, "web", "")
	if err := app.Auth().Setup(config.ModePassword, "password123", ""); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(app.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/v1/servers")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("loopback should be local, got %d", res.StatusCode)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/servers", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	if err := app.Auth().Require(req); err == nil {
		t.Fatal("remote request should require authentication")
	}
	state := app.Auth().State(req)
	if state.Local || state.Authenticated || !state.Required {
		t.Fatalf("remote state = %+v", state)
	}
	localReq := httptest.NewRequest(http.MethodGet, "/api/v1/servers", nil)
	localReq.RemoteAddr = "127.0.0.1:1234"
	localReq.Host = "127.0.0.1"
	localState := app.Auth().State(localReq)
	if !localState.Local || !localState.Authenticated || localState.Required {
		t.Fatalf("local state = %+v", localState)
	}
}

func TestCSRFRequired(t *testing.T) {
	ts, _, _ := newTestClient(t)
	res, err := http.Post(ts.URL+"/api/v1/auth/setup", "application/json", strings.NewReader(`{"mode":"none"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", res.StatusCode)
	}
}

func TestOpenExternalDesktopOnly(t *testing.T) {
	cfg := config.Default()
	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	var opened string
	app.SetOpenExternal(func(url string) error {
		opened = url
		return nil
	})
	body := strings.NewReader(`{"url":"https://github.com/CMR0649/MSM"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/open", body)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Host = "127.0.0.1"
	rec := httptest.NewRecorder()
	app.handleOpenExternal(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if opened != "https://github.com/CMR0649/MSM" {
		t.Fatalf("opened = %q", opened)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/open", strings.NewReader(`{"url":"https://github.com/beemdevelopment/Aegis/releases"}`))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Host = "127.0.0.1"
	app.handleOpenExternal(rec, req)
	if rec.Code != http.StatusOK || opened != "https://github.com/beemdevelopment/Aegis/releases" {
		t.Fatalf("aegis status = %d, opened = %q", rec.Code, opened)
	}

	app.shell = "web"
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/open", strings.NewReader(`{"url":"https://github.com/CMR0649/MSM"}`))
	app.handleOpenExternal(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("web status = %d", rec.Code)
	}
}

func TestSetupRejectsRemote(t *testing.T) {
	app := New(config.Default(), filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", strings.NewReader(`{"mode":"none"}`))
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()
	app.handleSetup(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from non-loopback, got %d", rec.Code)
	}
}

func TestSetupAllowsLoopbackWithoutSession(t *testing.T) {
	app := New(config.Default(), filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", strings.NewReader(`{"mode":"none"}`))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Host = "127.0.0.1"
	rec := httptest.NewRecorder()
	app.handleSetup(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback setup status = %d: %s", rec.Code, rec.Body.String())
	}
	if app.Config().Auth.Mode != config.ModeNone {
		t.Fatalf("mode = %q", app.Config().Auth.Mode)
	}
}

func TestReinitializeLocalOnly(t *testing.T) {
	ts, app, client := newTestClient(t)
	res, err := client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	csrf := csrfFor(t, client.Jar.(*cookiejar.Jar), ts.URL)
	sid := app.Auth().CreateSession(true)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/web/reinitialize", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
	req.AddCookie(&http.Cookie{Name: auth.CookieSession, Value: sid})
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("reinitialize status = %d", res.StatusCode)
	}
}

func TestStartStopWeb(t *testing.T) {
	cfg := config.Default()
	cfg.Web.Listen = "127.0.0.1"
	cfg.Web.Port = 0
	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	if err := app.StartWeb(); err != nil {
		t.Fatal(err)
	}
	app.webMu.Lock()
	addr := app.webLn.Addr().String()
	app.webMu.Unlock()
	res, err := http.Get("http://" + addr + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("meta status = %d", res.StatusCode)
	}
	app.StopWeb()
	time.Sleep(50 * time.Millisecond)
	if res, err := http.Get("http://" + addr + "/api/v1/meta"); err == nil {
		res.Body.Close()
		t.Fatal("web listener still accepting after StopWeb")
	}
}

func TestUpdateWebStartsListener(t *testing.T) {
	cfg := config.Default()
	cfg.Web.Listen = "127.0.0.1"
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	cfg.Web.Port = port

	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	if err := app.Auth().Setup(config.ModeNone, "", ""); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(app.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	res, err := client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	csrf := csrfFor(t, jar, ts.URL)
	sid := app.Auth().CreateSession(true)

	post := func(enabled bool) {
		body := fmt.Sprintf(`{"enabled":%t,"listen":"127.0.0.1","port":%d}`, enabled, port)
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/settings/web", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-MSM-CSRF", csrf)
		req.AddCookie(&http.Cookie{Name: auth.CookieSession, Value: sid})
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("update web status = %d", res.StatusCode)
		}
	}

	post(true)
	webURL := fmt.Sprintf("http://127.0.0.1:%d/api/v1/meta", port)
	res, err = http.Get(webURL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("web meta status = %d", res.StatusCode)
	}
	post(false)
	time.Sleep(50 * time.Millisecond)
	if res, err := http.Get(webURL); err == nil {
		res.Body.Close()
		t.Fatal("web listener still running after disable")
	}
}

func TestReinitializeAllowsLoopbackWithoutSession(t *testing.T) {
	app := New(config.Default(), filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	if err := app.Auth().Setup(config.ModePassword, "password123", ""); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/web/reinitialize", strings.NewReader(`{}`))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Host = "127.0.0.1"
	rec := httptest.NewRecorder()
	app.handleReinitialize(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reinitialize status = %d: %s", rec.Code, rec.Body.String())
	}
	if app.Config().Auth.Mode != config.ModeUnset {
		t.Fatalf("mode = %q", app.Config().Auth.Mode)
	}
}

func TestReinitializeCreatesLocalSession(t *testing.T) {
	cfg := config.Default()
	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "desktop", "")
	if err := app.Auth().Setup(config.ModePassword, "password123", ""); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(app.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	res, err := client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	csrf := csrfFor(t, jar, ts.URL)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/web/reinitialize", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("reinitialize status = %d", res.StatusCode)
	}

	res, err = client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `"local":true`) || !strings.Contains(string(body), `"needsSetup":true`) {
		t.Fatalf("meta after reinit = %s", body)
	}
}

func TestLoopbackCheckRejectsProxiedRemote(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Host = "127.0.0.1:25580"
	if !auth.IsLoopback(req) {
		t.Fatal("local request should be loopback")
	}
	req.Host = "msm.example.com"
	if auth.IsLoopback(req) {
		t.Fatal("non-loopback Host should not be local")
	}
	req.Host = "127.0.0.1:25580"
	req.Header.Set("X-Forwarded-For", "192.168.1.20")
	if auth.IsLoopback(req) {
		t.Fatal("forwarded remote client should not be local")
	}
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	if !auth.IsLoopback(req) {
		t.Fatal("forwarded loopback client should be local")
	}
}
