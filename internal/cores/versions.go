package cores

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func MinecraftVersions(ctx context.Context, source Source, kind string) ([]string, error) {
	var manifest mcManifest
	if err := getJSON(ctx, source.mojangManifest(), &manifest); err != nil {
		return nil, err
	}
	want := "release"
	if strings.EqualFold(kind, "snapshot") {
		want = "snapshot"
	}
	out := make([]string, 0, len(manifest.Versions))
	for _, v := range manifest.Versions {
		if v.Type == want {
			out = append(out, v.ID)
		}
	}
	return out, nil
}

func LoaderVersions(ctx context.Context, source Source, core, mc string) ([]string, error) {
	switch strings.ToLower(core) {
	case "vanilla", "snapshot", "spigot":
		return []string{}, nil
	case "paper":
		var builds []paperBuild
		if err := getJSON(ctx, paperFill+"/versions/"+mc+"/builds", &builds); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(builds))
		for _, b := range builds {
			out = append(out, fmt.Sprintf("%d", b.ID))
		}
		return out, nil
	case "purpur":
		var info purpurVersion
		if err := getJSON(ctx, purpurAPI+"/"+mc, &info); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(info.Builds.All))
		for i := len(info.Builds.All) - 1; i >= 0; i-- {
			out = append(out, info.Builds.All[i])
		}
		return out, nil
	case "fabric":
		var loaders []fabricLoader
		if err := getJSON(ctx, source.fabricMeta()+"/v2/versions/loader/"+mc, &loaders); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(loaders))
		for _, item := range loaders {
			out = append(out, item.Loader.Version)
		}
		return out, nil
	case "quilt":
		var loaders []quiltLoader
		if err := getJSON(ctx, source.quiltMeta()+"/v3/versions/loader/"+mc, &loaders); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(loaders))
		for _, item := range loaders {
			out = append(out, item.Loader.Version)
		}
		return out, nil
	case "forge":
		maven := source.forgeMaven()
		data, err := get(ctx, maven+"/net/minecraftforge/forge/maven-metadata.xml")
		if err != nil {
			return nil, err
		}
		meta, err := parseMavenMetadata(data)
		if err != nil {
			return nil, err
		}
		prefix := mc + "-"
		out := make([]string, 0)
		for _, v := range meta.Versioning.Versions {
			if strings.HasPrefix(v, prefix) {
				out = append(out, strings.TrimPrefix(v, prefix))
			}
		}
		sortVersionsDescending(out)
		return out, nil
	case "neoforge":
		if strings.HasPrefix(mc, "1.20.1") {
			return []string{}, nil
		}
		maven := source.neoForgeMaven()
		data, err := get(ctx, maven+"/net/neoforged/neoforge/maven-metadata.xml")
		if err != nil {
			return nil, err
		}
		meta, err := parseMavenMetadata(data)
		if err != nil {
			return nil, err
		}
		prefix := neoForgePrefix(mc)
		out := make([]string, 0)
		for _, v := range meta.Versioning.Versions {
			if strings.HasPrefix(v, prefix) {
				out = append(out, v)
			}
		}
		sortVersionsDescending(out)
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported core: %s", core)
	}
}

func sortVersionsDescending(list []string) {
	sort.SliceStable(list, func(i, j int) bool {
		return compareVersionText(list[i], list[j]) > 0
	})
}

func compareVersionText(a, b string) int {
	pa := versionNumbers(a)
	pb := versionNumbers(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

func versionNumbers(value string) []int {
	value = strings.SplitN(value, "-", 2)[0]
	parts := strings.Split(value, ".")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, _ := strconv.Atoi(part)
		out = append(out, n)
	}
	return out
}
