package config_test

import (
	"path/filepath"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/config"
)

func TestResolveDataDirPerOS(t *testing.T) {
	cases := []struct {
		name         string
		goos         string
		homeDir      string
		configDir    string
		localAppData string
		want         string
	}{
		{
			name:    "linux_uses_dot_gort_in_home",
			goos:    "linux",
			homeDir: "/home/alice",
			want:    filepath.Join("/home/alice", ".gort"),
		},
		{
			name:      "darwin_uses_application_support",
			goos:      "darwin",
			homeDir:   "/Users/alice",
			configDir: "/Users/alice/Library/Application Support",
			want:      filepath.Join("/Users/alice/Library/Application Support", "gort"),
		},
		{
			name:         "windows_uses_local_appdata",
			goos:         "windows",
			homeDir:      `C:\Users\alice`,
			configDir:    `C:\Users\alice\AppData\Roaming`,
			localAppData: `C:\Users\alice\AppData\Local`,
			want:         filepath.Join(`C:\Users\alice\AppData\Local`, "gort"),
		},
		{
			name:      "windows_falls_back_to_roaming_config_dir",
			goos:      "windows",
			homeDir:   `C:\Users\alice`,
			configDir: `C:\Users\alice\AppData\Roaming`,
			want:      filepath.Join(`C:\Users\alice\AppData\Roaming`, "gort"),
		},
		{
			name: "empty_env_falls_back_to_relative",
			goos: "linux",
			want: ".gort",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := config.ResolveDataDir(tc.goos, tc.homeDir, tc.configDir, tc.localAppData)
			if got != tc.want {
				t.Fatalf("ResolveDataDir() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDefaultPathsRespectGortHomeEnv(t *testing.T) {
	customHome := t.TempDir()
	t.Setenv("GORT_HOME", customHome)

	if got := config.DefaultDataDir(); got != customHome {
		t.Fatalf("DefaultDataDir() = %q, want %q", got, customHome)
	}
	if got := config.DefaultSQLitePath(); got != filepath.Join(customHome, "gort.db") {
		t.Fatalf("DefaultSQLitePath() = %q", got)
	}
	if got := config.DefaultPromptsDir(); got != filepath.Join(customHome, "prompts") {
		t.Fatalf("DefaultPromptsDir() = %q", got)
	}
	if got := config.DefaultLogPath(); got != filepath.Join(customHome, "gort.log") {
		t.Fatalf("DefaultLogPath() = %q", got)
	}
}
