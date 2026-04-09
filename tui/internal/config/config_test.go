package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultDBPath(t *testing.T) {
	os.Unsetenv("SEEN_DB_PATH")
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".seen", "seen.db")
	cfg := Parse([]string{})
	if cfg.DBPath != want {
		t.Errorf("default DBPath = %q, want %q", cfg.DBPath, want)
	}
}

func TestDBPathFromFlag(t *testing.T) {
	os.Unsetenv("SEEN_DB_PATH")
	cfg := Parse([]string{"--db", "/tmp/custom.db"})
	if cfg.DBPath != "/tmp/custom.db" {
		t.Errorf("DBPath = %q, want /tmp/custom.db", cfg.DBPath)
	}
}

func TestDBPathFromEnv(t *testing.T) {
	os.Setenv("SEEN_DB_PATH", "/tmp/env.db")
	defer os.Unsetenv("SEEN_DB_PATH")
	cfg := Parse([]string{})
	if cfg.DBPath != "/tmp/env.db" {
		t.Errorf("DBPath = %q, want /tmp/env.db", cfg.DBPath)
	}
}

func TestDBPathFlagOverridesEnv(t *testing.T) {
	os.Setenv("SEEN_DB_PATH", "/tmp/env.db")
	defer os.Unsetenv("SEEN_DB_PATH")
	cfg := Parse([]string{"--db", "/tmp/flag.db"})
	if cfg.DBPath != "/tmp/flag.db" {
		t.Errorf("DBPath = %q, want /tmp/flag.db", cfg.DBPath)
	}
}

func TestElectronDBPath(t *testing.T) {
	os.Unsetenv("SEEN_DB_PATH")
	cfg := Parse([]string{"--db-electron"})
	home, _ := os.UserHomeDir()
	var want string
	switch runtime.GOOS {
	case "darwin":
		want = filepath.Join(home, "Library", "Application Support", "seen-app", "seen.db")
	case "windows":
		want = filepath.Join(os.Getenv("APPDATA"), "seen-app", "seen.db")
	default:
		want = filepath.Join(home, ".config", "seen-app", "seen.db")
	}
	if cfg.DBPath != want {
		t.Errorf("electron DBPath = %q, want %q", cfg.DBPath, want)
	}
}
