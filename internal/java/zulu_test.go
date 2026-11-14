package java

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestZuluLatestSelectsStandardJDK(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`[
			{"name":"zulu21-ca-fx-jdk21-linux_x64.tar.gz","package_uuid":"fx","javafx_bundled":true,"crac_supported":false,"crs_supported":false,"hw_bitness":64,"archive_type":"tar.gz","lib_c_type":"glibc","download_url":"https://cdn.azul.com/zulu/bin/fx.tar.gz"},
			{"name":"zulu21-ca-crac-jdk21-linux_x64.tar.gz","package_uuid":"crac","javafx_bundled":false,"crac_supported":true,"crs_supported":false,"hw_bitness":64,"archive_type":"tar.gz","lib_c_type":"glibc","download_url":"https://cdn.azul.com/zulu/bin/crac.tar.gz"},
			{"name":"zulu21-ca-jdk21.0.13-linux_x64.tar.gz","package_uuid":"std","javafx_bundled":false,"crac_supported":false,"crs_supported":false,"hw_bitness":64,"archive_type":"tar.gz","lib_c_type":"glibc","download_url":"https://cdn.azul.com/zulu/bin/std.tar.gz","java_version":[21,0,13],"size":123}
		]`))
	})
	mux.HandleFunc("/std", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"sha256_hash":"abc","size":456}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := &zuluClient{httpClient: srv.Client(), baseURL: srv.URL, osName: "linux", archName: "x86_64"}
	pkg, err := c.latest(context.Background(), 21)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.URL != "https://cdn.azul.com/zulu/bin/std.tar.gz" || pkg.SHA256 != "abc" || pkg.Size != 456 || pkg.Version != "21.0.13" {
		t.Fatalf("package = %+v", pkg)
	}
}
