package server

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CMR0649/MSM/internal/config"
)

func newTestClient(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	cfg := config.Default()
	app := New(cfg, filepath.Join(t.TempDir(), "config.json"), "web", "")
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return ts, &http.Client{Jar: jar}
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
	ts, client := newTestClient(t)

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
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/setup", strings.NewReader(`{"mode":"none"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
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

func TestServersRequireAuth(t *testing.T) {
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
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.StatusCode)
	}
}

func TestCSRFRequired(t *testing.T) {
	ts, _ := newTestClient(t)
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
	rec := httptest.NewRecorder()
	app.handleOpenExternal(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if opened != "https://github.com/CMR0649/MSM" {
		t.Fatalf("opened = %q", opened)
	}

	app.shell = "web"
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/open", strings.NewReader(`{"url":"https://github.com/CMR0649/MSM"}`))
	app.handleOpenExternal(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("web status = %d", rec.Code)
	}
}
