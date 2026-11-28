package version

// These values are overridden at build time via -ldflags.
var (
	Version   = "dev"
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
