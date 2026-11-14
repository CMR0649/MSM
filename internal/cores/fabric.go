package cores

import (
	"context"
	"fmt"
)

type fabricLoader struct {
	Loader struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	} `json:"loader"`
}

type fabricInstaller struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

func installFabric(ctx context.Context, req Request) (Result, error) {
	var loaders []fabricLoader
	if err := getJSON(ctx, "https://meta.fabricmc.net/v2/versions/loader/"+req.MCVersion, &loaders); err != nil {
		return Result{}, fmt.Errorf("Fabric loaders: %w", err)
	}
	if len(loaders) == 0 {
		return Result{}, fmt.Errorf("Fabric has no loader for %s", req.MCVersion)
	}
	loader := loaders[0].Loader.Version
	if req.CoreVersion != "" {
		for _, item := range loaders {
			if item.Loader.Version == req.CoreVersion {
				loader = item.Loader.Version
				break
			}
		}
	}
	var installers []fabricInstaller
	if err := getJSON(ctx, "https://meta.fabricmc.net/v2/versions/installer", &installers); err != nil {
		return Result{}, fmt.Errorf("Fabric installer: %w", err)
	}
	if len(installers) == 0 {
		return Result{}, fmt.Errorf("Fabric has no installer")
	}
	installer := installers[0].Version
	url := fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/%s/server/jar", req.MCVersion, loader, installer)
	report(req, Progress{Phase: "downloading"})
	if err := download(ctx, url, filepathJoin(req.Dir, "server.jar"), "", "", req); err != nil {
		return Result{}, err
	}
	return Result{CoreVersion: loader, Launcher: "server.jar"}, nil
}
