package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DefaultDataDir returns the OS-standard per-user GORT data directory (overridable via GORT_HOME).
//   - Linux:   ~/.gort
//   - macOS:   ~/Library/Application Support/gort
//   - Windows: %LocalAppData%\gort (fallback %AppData%\gort)
func DefaultDataDir() string {
	if envHome := strings.TrimSpace(os.Getenv("GORT_HOME")); envHome != "" {
		return filepath.Clean(envHome)
	}
	homeDir, _ := os.UserHomeDir()
	configDir, _ := os.UserConfigDir()
	return ResolveDataDir(runtime.GOOS, homeDir, configDir, os.Getenv("LOCALAPPDATA"))
}

// ResolveDataDir computes the default GORT data directory for a given OS and environment directories.
func ResolveDataDir(goos, homeDir, configDir, localAppData string) string {
	switch goos {
	case "darwin":
		if strings.TrimSpace(configDir) != "" {
			return filepath.Join(configDir, "gort")
		}
	case "windows":
		if strings.TrimSpace(localAppData) != "" {
			return filepath.Join(localAppData, "gort")
		}
		if strings.TrimSpace(configDir) != "" {
			return filepath.Join(configDir, "gort")
		}
	}
	if strings.TrimSpace(homeDir) != "" {
		return filepath.Join(homeDir, ".gort")
	}
	return ".gort"
}

// DefaultSQLitePath returns the default SQLite database path inside DefaultDataDir.
func DefaultSQLitePath() string {
	return filepath.Join(DefaultDataDir(), "gort.db")
}

// DefaultPromptsDir returns the default benchmark CSV cache directory inside DefaultDataDir.
func DefaultPromptsDir() string {
	return filepath.Join(DefaultDataDir(), "prompts")
}

// DefaultLogPath returns the default live telemetry log file path inside DefaultDataDir.
func DefaultLogPath() string {
	return filepath.Join(DefaultDataDir(), "gort.log")
}
