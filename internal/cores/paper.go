package cores

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

const paperFill = "https://fill.papermc.io/v3/projects/paper"

type paperBuild struct {
	ID        int    `json:"id"`
	Channel   string `json:"channel"`
	Downloads map[string]struct {
		Name      string            `json:"name"`
		Size      int64             `json:"size"`
		URL       string            `json:"url"`
		Checksums map[string]string `json:"checksums"`
	} `json:"downloads"`
}

func installPaper(ctx context.Context, req Request) (Result, error) {
	var builds []paperBuild
	if err := getJSON(ctx, paperFill+"/versions/"+req.MCVersion+"/builds", &builds); err != nil {
		return Result{}, fmt.Errorf("Paper %s: %w", req.MCVersion, err)
	}
	if len(builds) == 0 {
		return Result{}, fmt.Errorf("Paper has no builds for %s", req.MCVersion)
	}
	selected := builds[0]
	wanted := strings.TrimSpace(req.CoreVersion)
	wanted = strings.TrimPrefix(wanted, "Build ")
	if n, err := strconv.Atoi(wanted); err == nil && n > 0 {
		for _, b := range builds {
			if b.ID == n {
				selected = b
				break
			}
		}
	}
	downloadInfo, ok := selected.Downloads["server:default"]
	if !ok || downloadInfo.URL == "" {
		return Result{}, fmt.Errorf("Paper build has no server download")
	}
	report(req, Progress{Phase: "downloading", Total: downloadInfo.Size})
	if err := download(ctx, downloadInfo.URL, filepathJoin(req.Dir, "server.jar"), downloadInfo.Checksums["sha256"], "", req); err != nil {
		return Result{}, err
	}
	return Result{CoreVersion: fmt.Sprintf("Build %d", selected.ID), Launcher: "server.jar"}, nil
}
