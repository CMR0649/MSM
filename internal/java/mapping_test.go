package java

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReleaseMajor(t *testing.T) {
	cases := map[string]int{
		"1.12.2":  8,
		"1.16.4":  8,
		"1.16.5":  8,
		"1.17":    16,
		"1.17.1":  16,
		"1.18":    17,
		"1.20.4":  17,
		"1.20.5":  21,
		"1.21.11": 21,
		"26.1":    25,
		"26.2":    25,
	}
	for version, want := range cases {
		got, err := releaseMajor(version)
		if err != nil || got != want {
			t.Fatalf("%s: got %d err %v, want %d", version, got, err, want)
		}
	}
	for _, version := range []string{"1.21.12", "1.22", "25.0"} {
		if _, err := releaseMajor(version); err == nil {
			t.Fatalf("%s: expected error", version)
		}
	}
}

func TestSnapshotMajorFromManifest(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"versions":[{"id":"24w14a","type":"snapshot","url":"` + "http://" + r.Host + `/24w14a.json"}]}`))
	})
	mux.HandleFunc("/24w14a.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"javaVersion":{"majorVersion":21}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resolver := &versionResolver{
		client:      srv.Client(),
		manifestURL: srv.URL + "/manifest.json",
	}
	got, err := resolver.RequiredMajor(context.Background(), "24w14a")
	if err != nil || got != 21 {
		t.Fatalf("snapshot: got %d err %v", got, err)
	}
}

func TestSnapshotManifestError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer srv.Close()
	resolver := &versionResolver{client: srv.Client(), manifestURL: srv.URL}
	if _, err := resolver.RequiredMajor(context.Background(), "24w14a"); err == nil || !strings.Contains(err.Error(), "manifest") {
		t.Fatalf("expected manifest error, got %v", err)
	}
}
