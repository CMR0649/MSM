package cores

import (
	"context"
	"fmt"
	"strings"
)

const vanillaManifest = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

type mcManifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"versions"`
}

type mcVersionJSON struct {
	ID        string `json:"id"`
	Downloads struct {
		Server struct {
			SHA1 string `json:"sha1"`
			Size int64  `json:"size"`
			URL  string `json:"url"`
		} `json:"server"`
	} `json:"downloads"`
}

func installVanilla(ctx context.Context, req Request) (Result, error) {
	var manifest mcManifest
	if err := getJSON(ctx, vanillaManifest, &manifest); err != nil {
		return Result{}, err
	}
	id := req.MCVersion
	if strings.EqualFold(req.Core, "Snapshot") {
		if req.CoreVersion != "" {
			id = req.CoreVersion
		} else {
			id = manifest.Latest.Snapshot
		}
	}
	var versionURL string
	for _, v := range manifest.Versions {
		if v.ID == id {
			versionURL = v.URL
			break
		}
	}
	if versionURL == "" {
		return Result{}, fmt.Errorf("Minecraft version %s not found", id)
	}
	var meta mcVersionJSON
	if err := getJSON(ctx, versionURL, &meta); err != nil {
		return Result{}, err
	}
	if meta.Downloads.Server.URL == "" {
		return Result{}, fmt.Errorf("Minecraft %s has no server download", id)
	}
	report(req, Progress{Phase: "downloading", Total: meta.Downloads.Server.Size})
	if err := download(ctx, meta.Downloads.Server.URL, filepathJoin(req.Dir, "server.jar"), "", meta.Downloads.Server.SHA1, req); err != nil {
		return Result{}, err
	}
	return Result{CoreVersion: id, Launcher: "server.jar"}, nil
}
