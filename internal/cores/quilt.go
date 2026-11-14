package cores

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type quiltLoader struct {
	Loader struct {
		Version string `json:"version"`
	} `json:"loader"`
}

type quiltInstaller struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

func installQuilt(ctx context.Context, req Request) (Result, error) {
	var loaders []quiltLoader
	metaBase := req.Source.quiltMeta()
	if err := getJSON(ctx, metaBase+"/v3/versions/loader/"+req.MCVersion, &loaders); err != nil {
		return Result{}, fmt.Errorf("Quilt loaders: %w", err)
	}
	if len(loaders) == 0 {
		return Result{}, fmt.Errorf("Quilt has no loader for %s", req.MCVersion)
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
	var installers []quiltInstaller
	if err := getJSON(ctx, metaBase+"/v3/versions/installer", &installers); err != nil || len(installers) == 0 {
		return Result{}, fmt.Errorf("Quilt installer: %w", err)
	}
	installer := installers[0]
	installerPath := filepath.Join(req.Dir, "quilt-installer.jar")
	report(req, Progress{Phase: "downloading"})
	if err := download(ctx, installer.URL, installerPath, "", "", req); err != nil {
		return Result{}, err
	}
	report(req, Progress{Phase: "installing", Message: "Quilt installer"})
	err := run(ctx, req.Dir, req.JavaPath, []string{
		"-jar", "quilt-installer.jar", "install", "server", req.MCVersion, loader,
		"--install-dir=" + req.Dir, "--download-server", "--create-scripts",
	}, filepath.Join(req.Dir, "install.log"), req.Log)
	_ = os.Remove(installerPath)
	if err != nil {
		return Result{}, fmt.Errorf("Quilt installer: %w", err)
	}
	launcher := "quilt-server-launch.jar"
	if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
		launcher = "server.jar"
		if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
			return Result{}, fmt.Errorf("Quilt installer did not create a server launcher")
		}
	}
	return Result{CoreVersion: loader, Launcher: launcher}, nil
}
