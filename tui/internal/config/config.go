package config

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	DBPath string
}

func Parse(args []string) Config {
	fs := flag.NewFlagSet("seen", flag.ContinueOnError)
	dbFlag := fs.String("db", "", "path to SQLite database file")
	electronFlag := fs.Bool("db-electron", false, "use Electron app's database")
	fs.Parse(args)

	var dbPath string
	switch {
	case *dbFlag != "":
		dbPath = *dbFlag
	case *electronFlag:
		dbPath = electronDBPath()
	case os.Getenv("SEEN_DB_PATH") != "":
		dbPath = os.Getenv("SEEN_DB_PATH")
	default:
		home, _ := os.UserHomeDir()
		dbPath = filepath.Join(home, ".seen", "seen.db")
	}

	return Config{DBPath: dbPath}
}

func electronDBPath() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "seen-app", "seen.db")
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "seen-app", "seen.db")
	default:
		return filepath.Join(home, ".config", "seen-app", "seen.db")
	}
}
