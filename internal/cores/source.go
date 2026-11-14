package cores

import "strings"

type Source string

const (
	SourceOfficial Source = "official"
	SourceBMCL     Source = "bmcl"
)

func SourceFromString(value string) Source {
	if strings.EqualFold(value, "bmcl") || strings.EqualFold(value, "bmclapi") {
		return SourceBMCL
	}
	return SourceOfficial
}

func (s Source) mojangManifest() string {
	if s == SourceBMCL {
		return "https://bmclapi2.bangbang93.com/mc/game/version_manifest_v2.json"
	}
	return "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
}

func (s Source) rewriteMojang(raw string) string {
	if s != SourceBMCL {
		return raw
	}
	raw = strings.Replace(raw, "https://piston-meta.mojang.com", "https://bmclapi2.bangbang93.com", 1)
	raw = strings.Replace(raw, "https://piston-data.mojang.com", "https://bmclapi2.bangbang93.com", 1)
	raw = strings.Replace(raw, "https://launchermeta.mojang.com", "https://bmclapi2.bangbang93.com", 1)
	raw = strings.Replace(raw, "https://launcher.mojang.com", "https://bmclapi2.bangbang93.com", 1)
	return raw
}

func (s Source) fabricMeta() string {
	if s == SourceBMCL {
		return "https://bmclapi2.bangbang93.com/fabric-meta"
	}
	return "https://meta.fabricmc.net"
}

func (s Source) fabricMaven(raw string) string {
	if s == SourceBMCL {
		return strings.Replace(raw, "https://maven.fabricmc.net", "https://bmclapi2.bangbang93.com/maven", 1)
	}
	return raw
}

func (s Source) quiltMeta() string {
	// BMCLAPI documents Quilt's upstream API as temporarily unavailable; use
	// the official service for both settings instead of failing.
	return "https://meta.quiltmc.org"
}

func (s Source) forgeMaven() string {
	if s == SourceBMCL {
		return "https://bmclapi2.bangbang93.com/maven"
	}
	return "https://maven.minecraftforge.net"
}

func (s Source) neoForgeMaven() string {
	if s == SourceBMCL {
		return "https://bmclapi2.bangbang93.com/maven"
	}
	return "https://maven.neoforged.net/releases"
}
