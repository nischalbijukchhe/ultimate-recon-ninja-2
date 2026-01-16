package environment

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Environment holds detected system information
type Environment struct {
	OS          string
	Arch        string
	IsKali      bool
	KaliVersion string
	GoVersion   string
}

// Detect analyzes the current environment
func Detect() *Environment {
	env := &Environment{
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
	}

// Detect Kali Linux
	isKali := detectKali()
	env.IsKali = isKali
	if isKali {
		env.KaliVersion = getKaliVersion()
	}

	return env
}

// detectKali checks if running on Kali Linux
func detectKali() bool {
	// Check /etc/os-release
	if osRelease, err := os.ReadFile("/etc/os-release"); err == nil {
		content := string(osRelease)
		if strings.Contains(content, "Kali") || strings.Contains(content, "kali") {
			return true
		}
	}

	// Check /etc/debian_version (Kali is Debian-based)
	if debianVersion, err := os.ReadFile("/etc/debian_version"); err == nil {
		// Kali-specific check
		if strings.Contains(string(debianVersion), "kali") {
			return true
		}
	}

	// Check for Kali-specific files
	kaliFiles := []string{
		"/usr/bin/kali-tweaks",
		"/usr/bin/kali-undercover",
		"/etc/kali-release",
	}
	for _, file := range kaliFiles {
		if _, err := os.Stat(file); err == nil {
			return true
		}
	}

	// Fallback: check hostname (not reliable but can help)
	if hostname, err := os.Hostname(); err == nil {
		if strings.Contains(strings.ToLower(hostname), "kali") {
			return true
		}
	}

	return false
}

// getKaliVersion attempts to get Kali Linux version
func getKaliVersion() string {
	// Try lsb_release
	if cmd := exec.Command("lsb_release", "-r", "-s"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			return strings.TrimSpace(string(output))
		}
	}

	// Try /etc/kali-release
	if content, err := os.ReadFile("/etc/kali-release"); err == nil {
		return strings.TrimSpace(string(content))
	}

	return "unknown"
}

// IsKaliLinux returns whether the environment is Kali Linux
func (e *Environment) IsKaliLinux() bool {
	return e.IsKali
}

// String returns a formatted environment string
func (e *Environment) String() string {
	if e.IsKali {
		return fmt.Sprintf("%s/%s (Kali Linux %s, Go %s)", 
			e.OS, e.Arch, e.KaliVersion, e.GoVersion)
	}
	return fmt.Sprintf("%s/%s (Go %s)", e.OS, e.Arch, e.GoVersion)
}
