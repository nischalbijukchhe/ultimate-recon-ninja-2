package version

import (
	"fmt"
	"runtime"
)

var (
	// Version is the semantic version (set at build time)
	Version = ""

	// GitCommit is the git commit hash (set at build time)
	GitCommit = ""

	// BuildDate is the build timestamp (set at build time)
	BuildDate = ""

	// GoVersion is the Go runtime version
	GoVersion = runtime.Version()

	// OSArch is the operating system and architecture
	OSArch = runtime.GOOS + "/" + runtime.GOARCH
)

// Info returns version information as a map
func Info() map[string]string {
	return map[string]string{
		"version":   Version,
		"commit":    GitCommit,
		"buildDate": BuildDate,
		"goVersion": GoVersion,
		"osArch":    OSArch,
	}
}

// String returns a formatted version string
func String() string {
	return fmt.Sprintf("USR v%s (commit: %s, built: %s, %s)", 
		Version, GitCommit, BuildDate, OSArch)
}
