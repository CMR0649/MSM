package cores

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const buildToolsURL = "https://hub.spigotmc.org/jenkins/job/BuildTools/lastSuccessfulBuild/artifact/target/BuildTools.jar"

func installSpigot(ctx context.Context, req Request) (Result, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return Result{}, fmt.Errorf("Spigot BuildTools requires Git")
	}
	buildTools := filepath.Join(req.Dir, "BuildTools.jar")
	report(req, Progress{Phase: "downloading", Message: "BuildTools"})
	if err := download(ctx, buildToolsURL, buildTools, "", "", req); err != nil {
		return Result{}, err
	}
	report(req, Progress{Phase: "installing", Message: "BuildTools 正在编译 Spigot，可能需要数分钟"})
	err := run(ctx, req.Dir, req.JavaPath, []string{"-jar", "BuildTools.jar", "--rev", req.MCVersion}, filepath.Join(req.Dir, "buildtools.log"), req.Log)
	if err != nil {
		return Result{}, fmt.Errorf("BuildTools: %w", err)
	}
	jar, err := findFile(req.Dir, "spigot-*.jar")
	if err != nil {
		return Result{}, fmt.Errorf("Spigot build did not produce a jar")
	}
	if filepath.Base(jar) != "server.jar" {
		_ = os.Remove(filepath.Join(req.Dir, "server.jar"))
		if err := os.Rename(jar, filepath.Join(req.Dir, "server.jar")); err != nil {
			return Result{}, err
		}
	}
	return Result{CoreVersion: req.MCVersion, Launcher: "server.jar"}, nil
}
