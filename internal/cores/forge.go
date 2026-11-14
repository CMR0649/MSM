package cores

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func installForge(ctx context.Context, req Request) (Result, error) {
	maven := req.Source.forgeMaven()
	data, err := get(ctx, maven+"/net/minecraftforge/forge/maven-metadata.xml")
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
	installerURL := maven + "/net/minecraftforge/forge/" + full + "/" + installerName
	installerPath := filepath.Join(req.Dir, installerName)
	report(req, Progress{Phase: "downloading", Message: "Forge installer"})
	if err := download(ctx, installerURL, installerPath, "", "", req); err != nil {
		return Result{}, err
	}
	report(req, Progress{Phase: "installing", Message: "Forge installer"})
	err = run(ctx, req.Dir, req.JavaPath, []string{"-jar", installerName, "--installServer"}, filepath.Join(req.Dir, "install.log"), req.Log)
	if err != nil {
		// Installers cache downloaded libraries; a second pass often succeeds
		// after a transient mirror/network failure.
		err = run(ctx, req.Dir, req.JavaPath, []string{"-jar", installerName, "--installServer"}, filepath.Join(req.Dir, "install.log"), req.Log)
	}
	_ = os.Remove(installerPath)
	if err != nil {
		return Result{}, fmt.Errorf("Forge installer: %w", err)
	}
	launcher, err := findForgeLauncher(req.Dir)
	if err != nil {
		return Result{}, err
	}
	return Result{CoreVersion: forgeVersion, Launcher: launcher}, nil
}

func findForgeLauncher(dir string) (string, error) {
	for _, name := range []string{"run.sh", "run.bat"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return name, nil
		}
	}
	// Forge 1.7.10–1.12.2 installers produce a universal launchable jar
	// instead of modern run scripts.
	matches, _ := filepath.Glob(filepath.Join(dir, "forge-*.jar"))
	for _, match := range matches {
		base := filepath.Base(match)
		if strings.HasSuffix(base, "-installer.jar") {
			continue
		}
		if strings.Contains(base, "-universal") {
			return base, nil
		}
	}
	if len(matches) > 0 {
		return filepath.Base(matches[0]), nil
	}
	return "", fmt.Errorf("Forge installer did not create a launcher")
}
