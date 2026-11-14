package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/java"
)

func managedJava(t *testing.T, app *App, name, version string) string {
	t.Helper()
	home := filepath.Join(app.Java().Root(), name)
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, bin := range []string{"java", "javac"} {
		if err := os.WriteFile(filepath.Join(home, "bin", bin), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	release := "JAVA_VERSION=\"" + version + "\"\nIMPLEMENTOR=\"Zulu\"\nOS_ARCH=\"x86_64\"\n"
	if err := os.WriteFile(filepath.Join(home, "release"), []byte(release), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(home, "bin", "java")
}

func addSession(req *http.Request, app *App) string {
	sid := app.Auth().CreateSession(true)
	req.AddCookie(&http.Cookie{Name: auth.CookieSession, Value: sid})
	return sid
}

func TestJavaAPI(t *testing.T) {
	ts, app, client := newTestClient(t)
	if err := app.Auth().Setup(config.ModeNone, "", ""); err != nil {
		t.Fatal(err)
	}
	path := managedJava(t, app, "J21", "21.0.13")
	if _, err := app.Java().Scan(t.Context()); err != nil {
		t.Fatal(err)
	}
	jar := client.Jar.(*cookiejar.Jar)
	meta, err := client.Get(ts.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	meta.Body.Close()
	csrf := csrfFor(t, jar, ts.URL)

	get := func(path string) *http.Response {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
		addSession(req, app)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	res := get("/api/v1/java/runtimes")
	var list struct {
		Runtimes []java.Runtime `json:"runtimes"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	var managed *java.Runtime
	for i := range list.Runtimes {
		if list.Runtimes[i].Managed {
			managed = &list.Runtimes[i]
			break
		}
	}
	if managed == nil || managed.Major != 21 || managed.Path != path {
		t.Fatalf("runtimes = %+v", list.Runtimes)
	}
	id := managed.ID

	res = get("/api/v1/java/recommend?mc=1.21.4")
	var rec java.Recommendation
	if err := json.NewDecoder(res.Body).Decode(&rec); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if rec.RequiredMajor != 21 || rec.Runtime == nil {
		t.Fatalf("recommend = %+v", rec)
	}

	body := strings.NewReader(`{"disabled":true}`)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/java/"+id+"/disabled", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
	addSession(req, app)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("disable status = %d", res.StatusCode)
	}
	if len(app.Config().Java.Disabled) != 1 || app.Config().Java.Disabled[0] != id {
		t.Fatalf("disabled = %v", app.Config().Java.Disabled)
	}
	if err := app.Java().SetDisabled(id, false); err != nil {
		t.Fatal(err)
	}

	// Create a server with an explicit managed Java path.
	payload := fmt.Sprintf(`{"name":"java-test","core":"Paper","coreVersion":"Build 423","version":"1.21.4","port":25570,"memoryMB":2048,"javaPath":%q}`, path)
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/servers", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MSM-CSRF", csrf)
	addSession(req, app)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", res.StatusCode)
	}
	var srv struct {
		JavaPath    string `json:"javaPath"`
		JavaVersion string `json:"javaVersion"`
	}
	if err := json.NewDecoder(res.Body).Decode(&srv); err != nil {
		t.Fatal(err)
	}
	if srv.JavaPath != path || srv.JavaVersion != "21.0.13" {
		t.Fatalf("server java = %+v", srv)
	}

	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/api/v1/java/"+id, nil)
	req.Header.Set("X-MSM-CSRF", csrf)
	addSession(req, app)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d", res.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(app.Java().Root(), "J21")); !os.IsNotExist(err) {
		t.Fatal("managed runtime directory should be removed")
	}
}
