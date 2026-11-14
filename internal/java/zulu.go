package java

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/CMR0649/MSM/internal/config"
)

const zuluAPIBase = "https://api.azul.com/metadata/v1/zulu/packages"

var proxyTransport atomic.Value

type dynamicTransport struct{}

func (dynamicTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	transport, _ := proxyTransport.Load().(http.RoundTripper)
	if transport == nil {
		transport = http.DefaultTransport
	}
	return transport.RoundTrip(req)
}

func init() {
	proxyTransport.Store(http.DefaultTransport)
}

func SetProxy(proxy config.Proxy) error {
	transport, err := proxy.Transport()
	if err != nil {
		return err
	}
	proxyTransport.Store(transport)
	return nil
}

type zuluItem struct {
	Name          string `json:"name"`
	DownloadURL   string `json:"download_url"`
	UUID          string `json:"package_uuid"`
	ArchiveType   string `json:"archive_type"`
	LibCType      string `json:"lib_c_type"`
	JavaFXBundled bool   `json:"javafx_bundled"`
	CRACSupported bool   `json:"crac_supported"`
	CRSSupported  bool   `json:"crs_supported"`
	HWBitness     int    `json:"hw_bitness"`
	Size          int64  `json:"size"`
	JavaVersion   []int  `json:"java_version"`
}

type zuluPackage struct {
	Name        string
	URL         string
	ArchiveType string
	SHA256      string
	Size        int64
	Version     string
}

type zuluClient struct {
	httpClient *http.Client
	baseURL    string
	osName     string
	archName   string
}

func newZuluClient() *zuluClient {
	return &zuluClient{
		httpClient: &http.Client{Transport: dynamicTransport{}, Timeout: 2 * time.Minute},
		baseURL:    zuluAPIBase,
		osName:     zuluOS(runtime.GOOS),
		archName:   zuluArch(runtime.GOARCH),
	}
}

func (c *zuluClient) latest(ctx context.Context, major int) (*zuluPackage, error) {
	if c.archName == "" {
		return nil, fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}
	archive := "tar.gz"
	if c.osName == "windows" {
		archive = "zip"
	}
	q := url.Values{}
	q.Set("java_version", strconv.Itoa(major))
	q.Set("os", c.osName)
	q.Set("arch", c.archName)
	q.Set("archive_type", archive)
	q.Set("java_package_type", "jdk")
	q.Set("release_status", "ga")
	q.Set("availability_types", "CA")
	q.Set("certifications", "tck")
	q.Set("latest", "true")
	q.Set("page_size", "50")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MSM")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("zulu metadata: %s", res.Status)
	}
	var items []zuluItem
	if err := json.NewDecoder(res.Body).Decode(&items); err != nil {
		return nil, err
	}
	var chosen *zuluItem
	for i := range items {
		item := &items[i]
		if item.JavaFXBundled || item.CRACSupported || item.CRSSupported {
			continue
		}
		if item.HWBitness != 0 && item.HWBitness != 64 {
			continue
		}
		if strings.Contains(item.Name, "musl") || strings.Contains(item.Name, "-fx-") || strings.Contains(item.Name, "-crac-") {
			continue
		}
		if c.osName == "linux" && item.LibCType != "" && item.LibCType != "glibc" {
			continue
		}
		chosen = item
		break
	}
	if chosen == nil {
		return nil, fmt.Errorf("no Zulu JDK %d package for %s/%s", major, c.osName, c.archName)
	}
	pkg := &zuluPackage{
		Name:        chosen.Name,
		URL:         chosen.DownloadURL,
		ArchiveType: chosen.ArchiveType,
		Size:        chosen.Size,
	}
	if len(chosen.JavaVersion) > 0 {
		parts := make([]string, len(chosen.JavaVersion))
		for i, v := range chosen.JavaVersion {
			parts[i] = strconv.Itoa(v)
		}
		pkg.Version = strings.Join(parts, ".")
	}
	// The list endpoint omits checksums; fetch the package detail.
	detailReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+chosen.UUID, nil)
	if err != nil {
		return nil, err
	}
	detailReq.Header.Set("User-Agent", "MSM")
	detailRes, err := c.httpClient.Do(detailReq)
	if err != nil {
		return nil, err
	}
	defer detailRes.Body.Close()
	if detailRes.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("zulu package detail: %s", detailRes.Status)
	}
	var detail struct {
		SHA256 string `json:"sha256_hash"`
		Size   int64  `json:"size"`
	}
	if err := json.NewDecoder(detailRes.Body).Decode(&detail); err != nil {
		return nil, err
	}
	if detail.SHA256 == "" {
		return nil, fmt.Errorf("zulu package has no checksum")
	}
	pkg.SHA256 = detail.SHA256
	if detail.Size > 0 {
		pkg.Size = detail.Size
	}
	if pkg.URL == "" || pkg.SHA256 == "" {
		return nil, fmt.Errorf("invalid Zulu package metadata")
	}
	return pkg, nil
}

func zuluOS(goos string) string {
	switch goos {
	case "linux":
		return "linux"
	case "windows":
		return "windows"
	case "darwin":
		return "macos"
	default:
		return goos
	}
}

func zuluArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "aarch64"
	default:
		return ""
	}
}
