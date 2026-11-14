package cores

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const forgeMetadata = "https://maven.minecraftforge.net/net/minecraftforge/forge/maven-metadata.xml"

func installForge(ctx context.Context, req Request) (Result, error) {
	data, err := get(ctx, forgeMetadata)
	if err != nil {
		return Result{}, fmt.Errorf("Forge metadata: %w", err)
	}
	meta, err := parseMavenMetadata(data)
	if err != nil {
		return Result{}, fmt.Errorf("Forge metadata: %w", err)
	}
	prefix := req.MCVersion + "-"
	forgeVersion := ""
	if req.CoreVersion != "" {
		full := prefix + strings.TrimPrefix(req.CoreVersion, prefix)
		for _, v := range meta.Versioning.Versions {
			if v == full {
				forgeVersion = req.CoreVersion
				break
			}
		}
	}
	if forgeVersion == "" {
		for _, v := range meta.Versioning.Versions {
			if strings.HasPrefix(v, prefix) {
				forgeVersion = strings.TrimPrefix(v, prefix)
			}
		}
	}
	if forgeVersion == "" {
		return Result{}, fmt.Errorf("Forge has no build for %s", req.MCVersion)
	}
	full := prefix + forgeVersion
	installerName := "forge-" + full + "-installer.jar"
	installerURL := "https://maven.minecraftforge.net/net/minecraftforge/forge/" + full + "/" + installerName
	installerPath := filepath.Join(req.Dir, installerName)
	report(req, Progress{Phase: "downloading", Message: "Forge installer"})
	if err := download(ctx, installerURL, installerPath, "", "", req); err != nil {
		return Result{}, err
	}
	report(req, Progress{Phase: "installing", Message: "Forge installer"})
	err = run(ctx, req.Dir, req.JavaPath, []string{"-jar", installerName, "--installServer"}, filepath.Join(req.Dir, "install.log"))
	_ = os.Remove(installerPath)
	if err != nil {
		return Result{}, fmt.Errorf("Forge installer: %w", err)
	}
	launcher := "run.sh"
	if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
		launcher = "run.bat"
		if _, err := os.Stat(filepath.Join(req.Dir, launcher)); err != nil {
			return Result{}, fmt.Errorf("Forge installer did not create a launcher")
		}
	}
	return Result{CoreVersion: forgeVersion, Launcher: launcher}, nil
}
