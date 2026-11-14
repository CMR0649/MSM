package cores

import (
	"context"
	"fmt"
	"strings"
)

const purpurAPI = "https://api.purpurmc.org/v2/purpur"

type purpurVersion struct {
	Builds struct {
		Latest string   `json:"latest"`
		All    []string `json:"all"`
	} `json:"builds"`
}

type purpurBuild struct {
	Build string `json:"build"`
	MD5   string `json:"md5"`
}

func installPurpur(ctx context.Context, req Request) (Result, error) {
	var info purpurVersion
	if err := getJSON(ctx, purpurAPI+"/"+req.MCVersion, &info); err != nil {
		return Result{}, fmt.Errorf("Purpur %s: %w", req.MCVersion, err)
	}
	build := info.Builds.Latest
	wanted := strings.TrimPrefix(strings.TrimSpace(req.CoreVersion), "Build ")
	if wanted != "" {
		for _, b := range info.Builds.All {
			if b == wanted {
				build = b
				break
			}
		}
	}
	if build == "" {
		return Result{}, fmt.Errorf("Purpur has no builds for %s", req.MCVersion)
	}
	var detail purpurBuild
	if err := getJSON(ctx, purpurAPI+"/"+req.MCVersion+"/"+build, &detail); err != nil {
		return Result{}, err
	}
	_ = detail.MD5 // retained for future verification; the download endpoint has no size header
	report(req, Progress{Phase: "downloading"})
	if err := download(ctx, purpurAPI+"/"+req.MCVersion+"/"+build+"/download", filepathJoin(req.Dir, "server.jar"), "", "", req); err != nil {
		return Result{}, err
	}
	return Result{CoreVersion: "Build " + build, Launcher: "server.jar"}, nil
}
