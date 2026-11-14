package cores

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func neoForgePrefix(mc string) string {
	parts := strings.Split(mc, ".")
	if len(parts) < 2 {
		return mc + "."
	}
	if parts[0] == "1" {
		minor := parts[1]
		patch := "0"
		if len(parts) > 2 {
			patch = parts[2]
		}
		return minor + "." + patch + "."
	}
	return mc + "."
}

func installNeoForge(ctx context.Context, req Request) (Result, error) {
	if strings.HasPrefix(req.MCVersion, "1.20.1") {
		return Result{}, fmt.Errorf("NeoForge 1.20.1 uses the legacy installer and is not supported")
	}
	maven := req.Source.neoForgeMaven()
	data, err := get(ctx, maven+"/net/neoforged/neoforge/maven-metadata.xml")
	if err != nil {
		return Result{}, fmt.Errorf("NeoForge metadata: %w", err)
	}
	meta, err := parseMavenMetadata(data)
	if err != nil {
		return Result{}, fmt.Errorf("NeoForge metadata: %w", err)
	}
	prefix := neoForgePrefix(req.MCVersion)
	version := ""
	if req.CoreVersion != "" {
		for _, v := range meta.Versioning.Versions {
			if v == req.CoreVersion {
				version = v
				break
			}
		}
	}
	if version == "" {
		for _, v := range meta.Versioning.Versions {
			if strings.HasPrefix(v, prefix) {
				version = v
			}
		}
	}
	if version == "" {
		return Result{}, fmt.Errorf("NeoForge has no build for %s", req.MCVersion)
	}
	installerName := "neoforge-" + version + "-installer.jar"
	installerURL := maven + "/net/neoforged/neoforge/" + version + "/" + installerName
	installerPath := filepath.Join(req.Dir, installerName)
	report(req, Progress{Phase: "downloading", Message: "NeoForge installer"})
	if err := download(ctx, installerURL, installerPath, "", "", req); err != nil {
		return Result{}, err
	}
	report(req, Progress{Phase: "installing", Message: "NeoForge installer"})
	err = run(ctx, req.Dir, req.JavaPath, []string{"-jar", installerName, "--installServer"}, filepath.Join(req.Dir, "install.log"), req.Log)
	if err != nil {
		// Installers cache libraries; retry once after a transient mirror failure.
		err = run(ctx, req.Dir, req.JavaPath, []string{"-jar", installerName, "--installServer"}, filepath.Join(req.Dir, "install.log"), req.Log)
	}
	_ = os.Remove(installerPath)
	if err != nil {
		return Result{}, fmt.Errorf("NeoForge installer: %w", err)
	}
	launcher := "run.sh"
	if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
		launcher = "run.bat"
		if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
			return Result{}, fmt.Errorf("NeoForge installer did not create a launcher")
		}
	}
	return Result{CoreVersion: version, Launcher: launcher}, nil
}
