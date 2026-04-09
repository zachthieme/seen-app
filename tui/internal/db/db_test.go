package db

import (
	"os"
	"path/filepath"
	"testing"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestOpenCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer d.Close()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("database file was not created")
	}
}

func TestOpenCreatesDirIfMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "dir", "test.db")
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer d.Close()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("database file was not created in nested dir")
	}
}

func TestMigrationsRun(t *testing.T) {
	d := testDB(t)
	tables := []string{"entries", "buckets", "generations", "settings", "feature_flags", "_migrations"}
	for _, table := range tables {
		var name string
		err := d.db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %q not found: %v", table, err)
		}
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	d1, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	d1.Close()
	d2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer d2.Close()
	var count int
	d2.db.QueryRow("SELECT COUNT(*) FROM _migrations").Scan(&count)
	if count != 3 {
		t.Errorf("migration count = %d, want 3", count)
	}
}

func TestDefaultBucketsSeeded(t *testing.T) {
	d := testDB(t)
	var count int
	d.db.QueryRow("SELECT COUNT(*) FROM buckets").Scan(&count)
	if count != 6 {
		t.Errorf("bucket count = %d, want 6", count)
	}
}
