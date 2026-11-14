package version

// These values are overridden at build time via -ldflags.
var (
	Version   = "build 261114 (仅供内部测试)"
	Commit    = "unknown"
	BuildTime = "unknown"
)

func String() string {
	if Commit == "" || Commit == "unknown" {
		return Version
	}
	if len(Commit) > 7 {
		return Version + " (" + Commit[:7] + ")"
	}
	return Version + " (" + Commit + ")"
}
