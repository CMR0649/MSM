package cores

import (
	"context"
	"fmt"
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
		for i := len(meta.Versioning.Versions) - 1; i >= 0; i-- {
			v := meta.Versioning.Versions[i]
			if strings.HasPrefix(v, prefix) {
				out = append(out, strings.TrimPrefix(v, prefix))
			}
		}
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
		for i := len(meta.Versioning.Versions) - 1; i >= 0; i-- {
			v := meta.Versioning.Versions[i]
			if strings.HasPrefix(v, prefix) {
				out = append(out, v)
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported core: %s", core)
	}
}
