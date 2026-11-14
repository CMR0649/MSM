package java

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultManifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

var releasePattern = regexp.MustCompile(`^(\d+)\.(\d+)(?:\.(\d+))?$`)

type mojangManifest struct {
	Versions []struct {
		ID          string `json:"id"`
		Type        string `json:"type"`
		URL         string `json:"url"`
		ReleaseTime string `json:"releaseTime"`
	} `json:"versions"`
}

type versionResolver struct {
	client       *http.Client
	manifestURL  string
	mu           sync.Mutex
	manifest     *mojangManifest
	manifestTime time.Time
}

func newVersionResolver() *versionResolver {
	return &versionResolver{
		client:      &http.Client{Transport: dynamicTransport{}, Timeout: 20 * time.Second},
		manifestURL: defaultManifestURL,
	}
}

// RequiredMajor returns the Java major version required by a Minecraft version.
// Release versions are resolved from the fixed table; snapshots and pre-releases
// are resolved through the Mojang version manifest.
func (r *versionResolver) RequiredMajor(ctx context.Context, mcVersion string) (int, error) {
	v := strings.TrimSpace(mcVersion)
	if v == "" {
		return 0, fmt.Errorf("empty minecraft version")
	}
	if releasePattern.MatchString(v) {
		return releaseMajor(v)
	}
	return r.resolveFromManifest(ctx, v)
}

func releaseMajor(v string) (int, error) {
	m := releasePattern.FindStringSubmatch(v)
	if m == nil {
		return 0, fmt.Errorf("not a release version: %s", v)
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch := 0
	if m[3] != "" {
		patch, _ = strconv.Atoi(m[3])
	}

	if major > 26 || (major == 26 && minor >= 1) {
		return 25, nil
	}
	if major != 1 {
		return 0, fmt.Errorf("unsupported minecraft version: %s", v)
	}
	switch {
	case compare3(1, minor, patch, 1, 16, 5) <= 0:
		return 8, nil
	case (minor == 17 && patch <= 1):
		return 16, nil
	case compare3(1, minor, patch, 1, 18, 0) >= 0 && compare3(1, minor, patch, 1, 20, 4) <= 0:
		return 17, nil
	case compare3(1, minor, patch, 1, 20, 5) >= 0 && compare3(1, minor, patch, 1, 21, 11) <= 0:
		return 21, nil
	default:
		return 0, fmt.Errorf("unsupported minecraft version: %s", v)
	}
}

func compare3(a1, a2, a3, b1, b2, b3 int) int {
	if a1 != b1 {
		if a1 < b1 {
			return -1
		}
		return 1
	}
	if a2 != b2 {
		if a2 < b2 {
			return -1
		}
		return 1
	}
	if a3 != b3 {
		if a3 < b3 {
			return -1
		}
		return 1
	}
	return 0
}

func (r *versionResolver) resolveFromManifest(ctx context.Context, id string) (int, error) {
	manifest, err := r.getManifest(ctx)
	if err != nil {
		return 0, err
	}
	var url string
	for _, v := range manifest.Versions {
		if v.ID == id {
			url = v.URL
			break
		}
	}
	if url == "" {
		return 0, fmt.Errorf("minecraft version %s not found in manifest", id)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	res, err := r.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fetch version json: %s", res.Status)
	}
	var data struct {
		JavaVersion struct {
			MajorVersion int `json:"majorVersion"`
		} `json:"javaVersion"`
	}
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return 0, err
	}
	if data.JavaVersion.MajorVersion == 0 {
		return 0, fmt.Errorf("version %s has no javaVersion", id)
	}
	return data.JavaVersion.MajorVersion, nil
}

func (r *versionResolver) getManifest(ctx context.Context) (*mojangManifest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.manifest != nil && time.Since(r.manifestTime) < time.Hour {
		return r.manifest, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.manifestURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch version manifest: %s", res.Status)
	}
	var m mojangManifest
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
		return nil, err
	}
	r.manifest = &m
	r.manifestTime = time.Now()
	return &m, nil
}
