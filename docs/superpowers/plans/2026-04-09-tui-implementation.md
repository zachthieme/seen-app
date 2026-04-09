# Seen TUI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a full-featured terminal UI for seen-app using Go and Bubble Tea, with full parity to the Electron desktop app.

**Architecture:** Single-model Bubble Tea app with sub-models per screen. Pure-Go SQLite database (same schema as Electron app). Raw HTTP clients for Ollama and Anthropic AI providers. Sidebar navigation with 4 screens + onboarding wizard.

**Tech Stack:** Go, charmbracelet/bubbletea, charmbracelet/bubbles, charmbracelet/lipgloss, modernc.org/sqlite

**Spec:** `docs/superpowers/specs/2026-04-09-tui-design.md`

---

## File Structure

```
tui/
├── go.mod
├── go.sum
├── cmd/seen/main.go                  # CLI entrypoint, flag parsing, DB init, tea.Program launch
├── internal/
│   ├── config/config.go              # DB path resolution (flags, env, defaults), CLI flag definitions
│   ├── config/config_test.go
│   ├── db/db.go                      # SQLite open, WAL, migrations runner, embedded SQL
│   ├── db/db_test.go
│   ├── db/entries.go                 # Entry CRUD queries
│   ├── db/entries_test.go
│   ├── db/buckets.go                 # Bucket CRUD queries
│   ├── db/buckets_test.go
│   ├── db/settings.go                # Settings get/set/getAll
│   ├── db/settings_test.go
│   ├── db/generations.go             # Generation get/save with content hash
│   ├── db/generations_test.go
│   ├── db/migrations/001_initial.sql
│   ├── db/migrations/002_schema_updates.sql
│   ├── db/migrations/003_bucket_hints.sql
│   ├── ai/provider.go                # Provider interface, factory, ChatMessage type
│   ├── ai/ollama.go                  # Ollama HTTP client (complete, stream, streamChat)
│   ├── ai/ollama_test.go
│   ├── ai/anthropic.go               # Anthropic HTTP client (complete, stream, streamChat)
│   ├── ai/anthropic_test.go
│   ├── ai/prompts.go                 # All prompt builders
│   ├── ai/prompts_test.go
│   ├── theme/theme.go                # Lip Gloss styles, colors, adaptive rendering
│   ├── app/app.go                    # Root tea.Model, screen management, global keys
│   ├── app/screen.go                 # Screen interface definition
│   ├── app/messages.go               # Shared tea.Msg types (navigation, AI streaming, etc.)
│   ├── component/sidebar.go          # Navigation sidebar component
│   ├── component/entryform.go        # Entry create/edit form
│   ├── component/entrylist.go        # Filterable entry list
│   ├── component/streamview.go       # Streaming AI output viewport
│   ├── component/chat.go             # Chat viewport for Ask
│   ├── component/modal.go            # Confirmation/quick-log modal overlay
│   ├── screen/onboarding.go          # 3-step first-run wizard
│   ├── screen/home.go                # Dashboard: greeting, stats, recent entries
│   ├── screen/log.go                 # Entry list + create/edit
│   ├── screen/amplify.go             # Brag doc, quarterly review, ask tabs
│   └── screen/settings.go            # Profile, AI, buckets, export
```

---

### Task 1: Project Scaffolding

**Files:**
- Create: `tui/go.mod`
- Create: `tui/cmd/seen/main.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd tui
go mod init github.com/leelakumili/seen-app/tui
```

- [ ] **Step 2: Create directory structure**

```bash
mkdir -p cmd/seen internal/{config,db/migrations,ai,theme,app,component,screen}
```

- [ ] **Step 3: Write main.go stub**

Create `tui/cmd/seen/main.go`:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("seen tui - coming soon")
	os.Exit(0)
}
```

- [ ] **Step 4: Install core dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/charmbracelet/lipgloss@latest
go get modernc.org/sqlite@latest
```

- [ ] **Step 5: Verify it builds and runs**

```bash
go run ./cmd/seen
```

Expected: prints "seen tui - coming soon"

- [ ] **Step 6: Commit**

```bash
git add tui/
git commit -m "feat(tui): scaffold Go module with dependencies"
```

---

### Task 2: Config — DB Path Resolution & CLI Flags

**Files:**
- Create: `tui/internal/config/config.go`
- Create: `tui/internal/config/config_test.go`

- [ ] **Step 1: Write failing tests for config**

Create `tui/internal/config/config_test.go`:

```go
package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultDBPath(t *testing.T) {
	// Clear env to test pure default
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
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd tui && go test ./internal/config/...
```

Expected: compilation failure — `Parse` not defined.

- [ ] **Step 3: Implement config**

Create `tui/internal/config/config.go`:

```go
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
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd tui && go test ./internal/config/... -v
```

Expected: all 5 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/internal/config/
git commit -m "feat(tui): add config with DB path resolution and CLI flags"
```

---

### Task 3: Database — Connection, Migrations, Embedded SQL

**Files:**
- Create: `tui/internal/db/db.go`
- Create: `tui/internal/db/db_test.go`
- Create: `tui/internal/db/migrations/001_initial.sql`
- Create: `tui/internal/db/migrations/002_schema_updates.sql`
- Create: `tui/internal/db/migrations/003_bucket_hints.sql`

- [ ] **Step 1: Copy migration SQL files**

Create `tui/internal/db/migrations/001_initial.sql`:

```sql
-- Seen v0.1.0 — Initial schema

CREATE TABLE IF NOT EXISTS entries (
  id           TEXT PRIMARY KEY,
  content      TEXT NOT NULL,
  entry_type   TEXT NOT NULL CHECK(entry_type IN ('win','blocker','shoutout','learning','delivery')),
  bucket       TEXT NOT NULL,
  impact_level TEXT NOT NULL CHECK(impact_level IN ('team','org','cross-org')),
  created_at   TEXT NOT NULL,
  archived_at  TEXT,
  deleted_at   TEXT
);

CREATE TABLE IF NOT EXISTS buckets (
  id                  TEXT PRIMARY KEY,
  name                TEXT NOT NULL,
  promo_criteria_hint TEXT,
  sort_order          INTEGER DEFAULT 0
);

INSERT OR IGNORE INTO buckets (id, name, promo_criteria_hint, sort_order) VALUES
  ('technical-scope',   'Technical Scope & Influence', 'Breadth, architectural decisions, cross-team technical impact', 1),
  ('people-impact',     'People Impact',               'Mentorship, unblocking, career development of others',          2),
  ('leadership-org',    'Leadership & Org Health',     'Process improvements, culture, team health',                    3),
  ('innovation-bets',   'Innovation & Bets',           'Risk-taking, new approaches, forward-looking work',             4),
  ('external-presence', 'External Presence',           'Talks, writing, community, recruiting signal',                  5),
  ('execution',         'Execution & Delivery',        'Shipping, reliability, concrete outcomes',                      6);

CREATE TABLE IF NOT EXISTS generations (
  id               TEXT PRIMARY KEY,
  type             TEXT NOT NULL CHECK(type IN ('one_on_one','brag_doc','quarterly')),
  date_range_start TEXT,
  date_range_end   TEXT,
  quarter          TEXT,
  year             INTEGER,
  output           TEXT NOT NULL,
  created_at       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
  key   TEXT PRIMARY KEY,
  value TEXT
);

CREATE TABLE IF NOT EXISTS feature_flags (
  flag       TEXT PRIMARY KEY,
  enabled    INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT
);

INSERT OR IGNORE INTO feature_flags (flag, enabled) VALUES
  ('insights',         0),
  ('annual_summary',   0),
  ('saas_mode',        0);

CREATE INDEX IF NOT EXISTS idx_entries_created  ON entries(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_entries_bucket   ON entries(bucket);
CREATE INDEX IF NOT EXISTS idx_entries_archived ON entries(archived_at);
CREATE INDEX IF NOT EXISTS idx_gen_type         ON generations(type, created_at DESC);
```

Create `tui/internal/db/migrations/002_schema_updates.sql`:

```sql
-- Seen v0.2.0 — Schema updates

ALTER TABLE entries ADD COLUMN shoutout_person TEXT;

CREATE TABLE IF NOT EXISTS generations_new (
  id               TEXT PRIMARY KEY,
  type             TEXT NOT NULL,
  date_range_start TEXT,
  date_range_end   TEXT,
  quarter          TEXT,
  year             INTEGER,
  month            INTEGER,
  content_hash     TEXT,
  output           TEXT NOT NULL,
  created_at       TEXT NOT NULL
);

INSERT INTO generations_new (id, type, date_range_start, date_range_end, quarter, year, output, created_at)
  SELECT id, type, date_range_start, date_range_end, quarter, year, output, created_at
  FROM generations;

DROP TABLE generations;
ALTER TABLE generations_new RENAME TO generations;

CREATE INDEX IF NOT EXISTS idx_gen_type ON generations(type, created_at DESC);

INSERT OR IGNORE INTO settings (key, value) VALUES ('target_role', '');
INSERT OR IGNORE INTO settings (key, value) VALUES ('target_date', '');
```

Create `tui/internal/db/migrations/003_bucket_hints.sql`:

```sql
-- Seen v0.3.0 — Update bucket hints

UPDATE buckets
SET promo_criteria_hint = 'Process improvements, culture, team health, hiring, cross-team facilitation'
WHERE id = 'leadership-org';

UPDATE buckets
SET promo_criteria_hint = 'Mentorship, unblocking, career development of others, hiring panel participation'
WHERE id = 'people-impact';
```

- [ ] **Step 2: Write failing tests for DB init and migrations**

Create `tui/internal/db/db_test.go`:

```go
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

	// Check that tables exist after migrations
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
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd tui && go test ./internal/db/... -v
```

Expected: compilation failure — `DB` and `Open` not defined.

- [ ] **Step 4: Implement database connection and migration runner**

Create `tui/internal/db/db.go`:

```go
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type DB struct {
	db *sql.DB
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if _, err := sqlDB.Exec("PRAGMA journal_mode=WAL"); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("set WAL mode: %w", err)
	}
	if _, err := sqlDB.Exec("PRAGMA foreign_keys=ON"); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	d := &DB{db: sqlDB}
	if err := d.runMigrations(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return d, nil
}

func (d *DB) Close() error {
	return d.db.Close()
}

func (d *DB) runMigrations() error {
	_, err := d.db.Exec(`
		CREATE TABLE IF NOT EXISTS _migrations (
			id     INTEGER PRIMARY KEY AUTOINCREMENT,
			name   TEXT NOT NULL UNIQUE,
			run_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var exists int
		d.db.QueryRow("SELECT COUNT(*) FROM _migrations WHERE name = ?", name).Scan(&exists)
		if exists > 0 {
			continue
		}

		sqlBytes, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		tx, err := d.db.Begin()
		if err != nil {
			return fmt.Errorf("begin tx for %s: %w", name, err)
		}

		if _, err := tx.Exec(string(sqlBytes)); err != nil {
			tx.Rollback()
			return fmt.Errorf("exec migration %s: %w", name, err)
		}

		if _, err := tx.Exec("INSERT INTO _migrations (name, run_at) VALUES (?, ?)", name, time.Now().UTC().Format(time.RFC3339)); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %s: %w", name, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
	}

	return nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd tui && go test ./internal/db/... -v
```

Expected: all 5 tests PASS.

- [ ] **Step 6: Commit**

```bash
git add tui/internal/db/
git commit -m "feat(tui): add SQLite connection with embedded migrations"
```

---

### Task 4: Database — Entry CRUD

**Files:**
- Create: `tui/internal/db/entries.go`
- Create: `tui/internal/db/entries_test.go`

- [ ] **Step 1: Write failing tests**

Create `tui/internal/db/entries_test.go`:

```go
package db

import (
	"testing"
)

func TestCreateAndListEntry(t *testing.T) {
	d := testDB(t)

	entry, err := d.CreateEntry(CreateEntryParams{
		Content:     "Shipped new auth flow",
		EntryType:   "win",
		Bucket:      "execution",
		ImpactLevel: "org",
	})
	if err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if entry.ID == "" {
		t.Error("entry ID is empty")
	}
	if entry.Content != "Shipped new auth flow" {
		t.Errorf("content = %q, want %q", entry.Content, "Shipped new auth flow")
	}

	entries, err := d.ListEntries(ListEntriesParams{})
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("len(entries) = %d, want 1", len(entries))
	}
	if entries[0].ID != entry.ID {
		t.Error("listed entry ID doesn't match created entry")
	}
}

func TestListEntriesFilterByBucket(t *testing.T) {
	d := testDB(t)

	d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	d.CreateEntry(CreateEntryParams{Content: "b", EntryType: "win", Bucket: "people-impact", ImpactLevel: "team"})

	bucket := "execution"
	entries, _ := d.ListEntries(ListEntriesParams{Bucket: &bucket})
	if len(entries) != 1 {
		t.Errorf("filtered len = %d, want 1", len(entries))
	}
}

func TestListEntriesExcludesDeleted(t *testing.T) {
	d := testDB(t)

	entry, _ := d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	d.DeleteEntry(entry.ID)

	entries, _ := d.ListEntries(ListEntriesParams{})
	if len(entries) != 0 {
		t.Errorf("len = %d, want 0 (deleted entry should be excluded)", len(entries))
	}
}

func TestUpdateEntry(t *testing.T) {
	d := testDB(t)

	entry, _ := d.CreateEntry(CreateEntryParams{Content: "old", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})

	newContent := "new"
	updated, err := d.UpdateEntry(entry.ID, UpdateEntryParams{Content: &newContent})
	if err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	if updated.Content != "new" {
		t.Errorf("content = %q, want %q", updated.Content, "new")
	}
}

func TestCreateEntryWithShoutout(t *testing.T) {
	d := testDB(t)

	person := "Alice"
	entry, err := d.CreateEntry(CreateEntryParams{
		Content:        "Great work on the deploy",
		EntryType:      "shoutout",
		Bucket:         "people-impact",
		ImpactLevel:    "team",
		ShoutoutPerson: &person,
	})
	if err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if entry.ShoutoutPerson == nil || *entry.ShoutoutPerson != "Alice" {
		t.Errorf("shoutout_person = %v, want Alice", entry.ShoutoutPerson)
	}
}

func TestDeleteEntry(t *testing.T) {
	d := testDB(t)

	entry, _ := d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	err := d.DeleteEntry(entry.ID)
	if err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
}

func TestListEntriesWithLimit(t *testing.T) {
	d := testDB(t)

	for i := 0; i < 5; i++ {
		d.CreateEntry(CreateEntryParams{Content: "entry", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	}

	limit := 3
	entries, _ := d.ListEntries(ListEntriesParams{Limit: &limit})
	if len(entries) != 3 {
		t.Errorf("len = %d, want 3", len(entries))
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd tui && go test ./internal/db/... -run TestCreate -v
```

Expected: compilation failure.

- [ ] **Step 3: Implement entry CRUD**

Create `tui/internal/db/entries.go`:

```go
package db

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID             string
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	CreatedAt      string
	ArchivedAt     *string
	DeletedAt      *string
	ShoutoutPerson *string
}

type CreateEntryParams struct {
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	ShoutoutPerson *string
}

type UpdateEntryParams struct {
	Content        *string
	EntryType      *string
	Bucket         *string
	ImpactLevel    *string
	ShoutoutPerson *string
}

type ListEntriesParams struct {
	Bucket *string
	Limit  *int
}

func (d *DB) CreateEntry(p CreateEntryParams) (Entry, error) {
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := d.db.Exec(
		`INSERT INTO entries (id, content, entry_type, bucket, impact_level, shoutout_person, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, p.Content, p.EntryType, p.Bucket, p.ImpactLevel, p.ShoutoutPerson, now,
	)
	if err != nil {
		return Entry{}, fmt.Errorf("insert entry: %w", err)
	}

	return d.getEntry(id)
}

func (d *DB) ListEntries(p ListEntriesParams) ([]Entry, error) {
	query := "SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person FROM entries WHERE deleted_at IS NULL AND archived_at IS NULL"
	var args []any

	if p.Bucket != nil {
		query += " AND bucket = ?"
		args = append(args, *p.Bucket)
	}

	query += " ORDER BY created_at DESC"

	if p.Limit != nil {
		query += " LIMIT ?"
		args = append(args, *p.Limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (d *DB) UpdateEntry(id string, p UpdateEntryParams) (Entry, error) {
	var sets []string
	var args []any

	if p.Content != nil {
		sets = append(sets, "content = ?")
		args = append(args, *p.Content)
	}
	if p.EntryType != nil {
		sets = append(sets, "entry_type = ?")
		args = append(args, *p.EntryType)
	}
	if p.Bucket != nil {
		sets = append(sets, "bucket = ?")
		args = append(args, *p.Bucket)
	}
	if p.ImpactLevel != nil {
		sets = append(sets, "impact_level = ?")
		args = append(args, *p.ImpactLevel)
	}
	if p.ShoutoutPerson != nil {
		sets = append(sets, "shoutout_person = ?")
		args = append(args, *p.ShoutoutPerson)
	}

	if len(sets) == 0 {
		return d.getEntry(id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE entries SET %s WHERE id = ?", strings.Join(sets, ", "))
	if _, err := d.db.Exec(query, args...); err != nil {
		return Entry{}, fmt.Errorf("update entry: %w", err)
	}

	return d.getEntry(id)
}

func (d *DB) DeleteEntry(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := d.db.Exec("UPDATE entries SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

func (d *DB) getEntry(id string) (Entry, error) {
	var e Entry
	err := d.db.QueryRow(
		"SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person FROM entries WHERE id = ?", id,
	).Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson)
	if err != nil {
		return Entry{}, fmt.Errorf("get entry %s: %w", id, err)
	}
	return e, nil
}

// ListEntriesByDateRange returns non-deleted, non-archived entries within the date range.
func (d *DB) ListEntriesByDateRange(start, end string) ([]Entry, error) {
	rows, err := d.db.Query(
		`SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person
		 FROM entries
		 WHERE deleted_at IS NULL AND archived_at IS NULL
		   AND created_at >= ? AND created_at < ?
		 ORDER BY created_at DESC`,
		start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("list entries by date range: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ArchiveOldEntries sets archived_at on entries older than the given number of days.
func (d *DB) ArchiveOldEntries(days int) (int64, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	now := time.Now().UTC().Format(time.RFC3339)
	result, err := d.db.Exec(
		"UPDATE entries SET archived_at = ? WHERE archived_at IS NULL AND deleted_at IS NULL AND created_at < ?",
		now, cutoff,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
```

- [ ] **Step 4: Add uuid dependency**

```bash
cd tui && go get github.com/google/uuid
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd tui && go test ./internal/db/... -v
```

Expected: all entry tests PASS.

- [ ] **Step 6: Commit**

```bash
git add tui/internal/db/entries.go tui/internal/db/entries_test.go tui/go.mod tui/go.sum
git commit -m "feat(tui): add entry CRUD with date range queries and auto-archive"
```

---

### Task 5: Database — Bucket CRUD

**Files:**
- Create: `tui/internal/db/buckets.go`
- Create: `tui/internal/db/buckets_test.go`

- [ ] **Step 1: Write failing tests**

Create `tui/internal/db/buckets_test.go`:

```go
package db

import (
	"testing"
)

func TestListBuckets(t *testing.T) {
	d := testDB(t)

	buckets, err := d.ListBuckets()
	if err != nil {
		t.Fatalf("ListBuckets: %v", err)
	}
	if len(buckets) != 6 {
		t.Errorf("len = %d, want 6 (default buckets)", len(buckets))
	}
	// Should be ordered by sort_order
	if buckets[0].Name != "Technical Scope & Influence" {
		t.Errorf("first bucket = %q, want Technical Scope & Influence", buckets[0].Name)
	}
}

func TestCreateBucket(t *testing.T) {
	d := testDB(t)

	hint := "Custom hint"
	bucket, err := d.CreateBucket("Custom Bucket", &hint)
	if err != nil {
		t.Fatalf("CreateBucket: %v", err)
	}
	if bucket.Name != "Custom Bucket" {
		t.Errorf("name = %q, want Custom Bucket", bucket.Name)
	}
	if bucket.SortOrder != 7 {
		t.Errorf("sort_order = %d, want 7 (max+1)", bucket.SortOrder)
	}
}

func TestUpdateBucket(t *testing.T) {
	d := testDB(t)

	buckets, _ := d.ListBuckets()
	id := buckets[0].ID

	newName := "Renamed"
	updated, err := d.UpdateBucket(id, UpdateBucketParams{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateBucket: %v", err)
	}
	if updated.Name != "Renamed" {
		t.Errorf("name = %q, want Renamed", updated.Name)
	}
}

func TestDeleteBucketWithNoEntries(t *testing.T) {
	d := testDB(t)

	hint := "test"
	bucket, _ := d.CreateBucket("Deletable", &hint)
	err := d.DeleteBucket(bucket.ID)
	if err != nil {
		t.Fatalf("DeleteBucket: %v", err)
	}
}

func TestDeleteBucketWithEntriesFails(t *testing.T) {
	d := testDB(t)

	d.CreateEntry(CreateEntryParams{Content: "test", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	err := d.DeleteBucket("execution")
	if err == nil {
		t.Error("expected error deleting bucket with entries")
	}
}

func TestBucketNameMap(t *testing.T) {
	d := testDB(t)
	m, err := d.BucketNameMap()
	if err != nil {
		t.Fatalf("BucketNameMap: %v", err)
	}
	if m["execution"] != "Execution & Delivery" {
		t.Errorf("execution = %q, want Execution & Delivery", m["execution"])
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd tui && go test ./internal/db/... -run TestList.*Bucket -v
```

Expected: compilation failure.

- [ ] **Step 3: Implement bucket CRUD**

Create `tui/internal/db/buckets.go`:

```go
package db

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Bucket struct {
	ID                string
	Name              string
	PromoCriteriaHint string
	SortOrder         int
}

type UpdateBucketParams struct {
	Name              *string
	PromoCriteriaHint *string
	SortOrder         *int
}

func (d *DB) ListBuckets() ([]Bucket, error) {
	rows, err := d.db.Query("SELECT id, name, COALESCE(promo_criteria_hint, ''), sort_order FROM buckets ORDER BY sort_order, name")
	if err != nil {
		return nil, fmt.Errorf("list buckets: %w", err)
	}
	defer rows.Close()

	var buckets []Bucket
	for rows.Next() {
		var b Bucket
		if err := rows.Scan(&b.ID, &b.Name, &b.PromoCriteriaHint, &b.SortOrder); err != nil {
			return nil, fmt.Errorf("scan bucket: %w", err)
		}
		buckets = append(buckets, b)
	}
	return buckets, rows.Err()
}

func (d *DB) CreateBucket(name string, hint *string) (Bucket, error) {
	id := uuid.New().String()

	var maxOrder int
	d.db.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM buckets").Scan(&maxOrder)

	hintVal := ""
	if hint != nil {
		hintVal = *hint
	}

	_, err := d.db.Exec(
		"INSERT INTO buckets (id, name, promo_criteria_hint, sort_order) VALUES (?, ?, ?, ?)",
		id, name, hintVal, maxOrder+1,
	)
	if err != nil {
		return Bucket{}, fmt.Errorf("insert bucket: %w", err)
	}

	return Bucket{ID: id, Name: name, PromoCriteriaHint: hintVal, SortOrder: maxOrder + 1}, nil
}

func (d *DB) UpdateBucket(id string, p UpdateBucketParams) (Bucket, error) {
	var sets []string
	var args []any

	if p.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *p.Name)
	}
	if p.PromoCriteriaHint != nil {
		sets = append(sets, "promo_criteria_hint = ?")
		args = append(args, *p.PromoCriteriaHint)
	}
	if p.SortOrder != nil {
		sets = append(sets, "sort_order = ?")
		args = append(args, *p.SortOrder)
	}

	if len(sets) == 0 {
		return d.getBucket(id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE buckets SET %s WHERE id = ?", strings.Join(sets, ", "))
	if _, err := d.db.Exec(query, args...); err != nil {
		return Bucket{}, fmt.Errorf("update bucket: %w", err)
	}

	return d.getBucket(id)
}

func (d *DB) DeleteBucket(id string) error {
	var count int
	d.db.QueryRow("SELECT COUNT(*) FROM entries WHERE bucket = ? AND deleted_at IS NULL", id).Scan(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete bucket: %d active entries use it", count)
	}

	_, err := d.db.Exec("DELETE FROM buckets WHERE id = ?", id)
	return err
}

func (d *DB) getBucket(id string) (Bucket, error) {
	var b Bucket
	err := d.db.QueryRow("SELECT id, name, COALESCE(promo_criteria_hint, ''), sort_order FROM buckets WHERE id = ?", id).
		Scan(&b.ID, &b.Name, &b.PromoCriteriaHint, &b.SortOrder)
	if err != nil {
		return Bucket{}, fmt.Errorf("get bucket %s: %w", id, err)
	}
	return b, nil
}

// BucketNameMap returns a map of bucket ID -> bucket name for prompt building.
func (d *DB) BucketNameMap() (map[string]string, error) {
	buckets, err := d.ListBuckets()
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(buckets))
	for _, b := range buckets {
		m[b.ID] = b.Name
	}
	return m, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd tui && go test ./internal/db/... -v
```

Expected: all bucket tests PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/internal/db/buckets.go tui/internal/db/buckets_test.go
git commit -m "feat(tui): add bucket CRUD with name map helper"
```

---

### Task 6: Database — Settings & Generations

**Files:**
- Create: `tui/internal/db/settings.go`
- Create: `tui/internal/db/settings_test.go`
- Create: `tui/internal/db/generations.go`
- Create: `tui/internal/db/generations_test.go`

- [ ] **Step 1: Write failing tests for settings**

Create `tui/internal/db/settings_test.go`:

```go
package db

import (
	"testing"
)

func TestSetAndGetSetting(t *testing.T) {
	d := testDB(t)

	err := d.SetSetting("user_name", "Alice")
	if err != nil {
		t.Fatalf("SetSetting: %v", err)
	}

	val, err := d.GetSetting("user_name")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if val != "Alice" {
		t.Errorf("value = %q, want Alice", val)
	}
}

func TestGetSettingMissing(t *testing.T) {
	d := testDB(t)

	val, err := d.GetSetting("nonexistent")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if val != "" {
		t.Errorf("value = %q, want empty string", val)
	}
}

func TestSetSettingUpserts(t *testing.T) {
	d := testDB(t)

	d.SetSetting("key", "v1")
	d.SetSetting("key", "v2")

	val, _ := d.GetSetting("key")
	if val != "v2" {
		t.Errorf("value = %q, want v2", val)
	}
}

func TestGetAllSettings(t *testing.T) {
	d := testDB(t)

	d.SetSetting("user_name", "Alice")
	d.SetSetting("ai_provider", "ollama")

	all, err := d.GetAllSettings()
	if err != nil {
		t.Fatalf("GetAllSettings: %v", err)
	}
	if all["user_name"] != "Alice" {
		t.Errorf("user_name = %q, want Alice", all["user_name"])
	}
	if all["ai_provider"] != "ollama" {
		t.Errorf("ai_provider = %q, want ollama", all["ai_provider"])
	}
}
```

- [ ] **Step 2: Write failing tests for generations**

Create `tui/internal/db/generations_test.go`:

```go
package db

import (
	"testing"
)

func TestSaveAndGetGeneration(t *testing.T) {
	d := testDB(t)

	id, err := d.SaveGeneration(SaveGenerationParams{
		Type:        "brag_month",
		Quarter:     "Q1",
		Year:        2026,
		Month:       intPtr(1),
		ContentHash: "abc123",
		Output:      "Generated brag doc content",
	})
	if err != nil {
		t.Fatalf("SaveGeneration: %v", err)
	}
	if id == "" {
		t.Error("id is empty")
	}

	gen, err := d.GetGeneration(GetGenerationParams{
		Type:  "brag_month",
		Year:  intPtr(2026),
		Month: intPtr(1),
	})
	if err != nil {
		t.Fatalf("GetGeneration: %v", err)
	}
	if gen == nil {
		t.Fatal("generation is nil")
	}
	if gen.Output != "Generated brag doc content" {
		t.Errorf("output = %q", gen.Output)
	}
}

func TestGetGenerationMissing(t *testing.T) {
	d := testDB(t)

	gen, err := d.GetGeneration(GetGenerationParams{
		Type:    "quarterly",
		Quarter: strPtr("Q1"),
		Year:    intPtr(2026),
	})
	if err != nil {
		t.Fatalf("GetGeneration: %v", err)
	}
	if gen != nil {
		t.Error("expected nil for missing generation")
	}
}

func TestUpdateGenerationOutput(t *testing.T) {
	d := testDB(t)

	id, _ := d.SaveGeneration(SaveGenerationParams{
		Type:    "quarterly",
		Quarter: "Q1",
		Year:    2026,
		Output:  "original",
	})

	err := d.UpdateGenerationOutput(id, "updated")
	if err != nil {
		t.Fatalf("UpdateGenerationOutput: %v", err)
	}

	gen, _ := d.GetGeneration(GetGenerationParams{
		Type:    "quarterly",
		Quarter: strPtr("Q1"),
		Year:    intPtr(2026),
	})
	if gen.Output != "updated" {
		t.Errorf("output = %q, want updated", gen.Output)
	}
}

func intPtr(i int) *int       { return &i }
func strPtr(s string) *string { return &s }
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd tui && go test ./internal/db/... -run "TestSet|TestGet.*Setting|TestSave|TestUpdate.*Generation" -v
```

Expected: compilation failure.

- [ ] **Step 4: Implement settings**

Create `tui/internal/db/settings.go`:

```go
package db

import (
	"database/sql"
	"fmt"
)

func (d *DB) GetSetting(key string) (string, error) {
	var val sql.NullString
	err := d.db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get setting %s: %w", key, err)
	}
	if !val.Valid {
		return "", nil
	}
	return val.String, nil
}

func (d *DB) SetSetting(key, value string) error {
	_, err := d.db.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
		key, value,
	)
	return err
}

func (d *DB) GetAllSettings() (map[string]string, error) {
	rows, err := d.db.Query("SELECT key, COALESCE(value, '') FROM settings")
	if err != nil {
		return nil, fmt.Errorf("get all settings: %w", err)
	}
	defer rows.Close()

	m := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("scan setting: %w", err)
		}
		m[k] = v
	}
	return m, rows.Err()
}
```

- [ ] **Step 5: Implement generations**

Create `tui/internal/db/generations.go`:

```go
package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Generation struct {
	ID             string
	Type           string
	DateRangeStart *string
	DateRangeEnd   *string
	Quarter        *string
	Year           *int
	Month          *int
	ContentHash    *string
	Output         string
	CreatedAt      string
}

type SaveGenerationParams struct {
	Type           string
	DateRangeStart string
	DateRangeEnd   string
	Quarter        string
	Year           int
	Month          *int
	ContentHash    string
	Output         string
}

type GetGenerationParams struct {
	Type    string
	Quarter *string
	Year    *int
	Month   *int
}

func (d *DB) SaveGeneration(p SaveGenerationParams) (string, error) {
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	var drs, dre, q, ch sql.NullString
	var y, m sql.NullInt64

	if p.DateRangeStart != "" {
		drs = sql.NullString{String: p.DateRangeStart, Valid: true}
	}
	if p.DateRangeEnd != "" {
		dre = sql.NullString{String: p.DateRangeEnd, Valid: true}
	}
	if p.Quarter != "" {
		q = sql.NullString{String: p.Quarter, Valid: true}
	}
	if p.Year != 0 {
		y = sql.NullInt64{Int64: int64(p.Year), Valid: true}
	}
	if p.Month != nil {
		m = sql.NullInt64{Int64: int64(*p.Month), Valid: true}
	}
	if p.ContentHash != "" {
		ch = sql.NullString{String: p.ContentHash, Valid: true}
	}

	_, err := d.db.Exec(
		`INSERT INTO generations (id, type, date_range_start, date_range_end, quarter, year, month, content_hash, output, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.Type, drs, dre, q, y, m, ch, p.Output, now,
	)
	if err != nil {
		return "", fmt.Errorf("save generation: %w", err)
	}
	return id, nil
}

func (d *DB) GetGeneration(p GetGenerationParams) (*Generation, error) {
	query := "SELECT id, type, date_range_start, date_range_end, quarter, year, month, content_hash, output, created_at FROM generations WHERE type = ?"
	args := []any{p.Type}

	if p.Quarter != nil {
		query += " AND quarter = ?"
		args = append(args, *p.Quarter)
	}
	if p.Year != nil {
		query += " AND year = ?"
		args = append(args, *p.Year)
	}
	if p.Month != nil {
		query += " AND month = ?"
		args = append(args, *p.Month)
	}

	query += " ORDER BY created_at DESC LIMIT 1"

	var g Generation
	err := d.db.QueryRow(query, args...).Scan(
		&g.ID, &g.Type, &g.DateRangeStart, &g.DateRangeEnd,
		&g.Quarter, &g.Year, &g.Month, &g.ContentHash, &g.Output, &g.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get generation: %w", err)
	}
	return &g, nil
}

func (d *DB) UpdateGenerationOutput(id, output string) error {
	_, err := d.db.Exec("UPDATE generations SET output = ? WHERE id = ?", output, id)
	return err
}
```

- [ ] **Step 6: Run all tests**

```bash
cd tui && go test ./internal/db/... -v
```

Expected: all tests PASS.

- [ ] **Step 7: Commit**

```bash
git add tui/internal/db/settings.go tui/internal/db/settings_test.go tui/internal/db/generations.go tui/internal/db/generations_test.go
git commit -m "feat(tui): add settings and generations CRUD with content hash caching"
```

---

### Task 7: AI — Prompt Builders

**Files:**
- Create: `tui/internal/ai/prompts.go`
- Create: `tui/internal/ai/prompts_test.go`

- [ ] **Step 1: Write failing tests**

Create `tui/internal/ai/prompts_test.go`:

```go
package ai

import (
	"strings"
	"testing"
)

func TestBuildSuggestPrompt(t *testing.T) {
	prompt := BuildSuggestPrompt("Shipped the new checkout flow")
	if !strings.Contains(prompt, "Shipped the new checkout flow") {
		t.Error("prompt should contain the entry content")
	}
	if !strings.Contains(prompt, "bucket") {
		t.Error("prompt should mention bucket classification")
	}
	if !strings.Contains(prompt, "JSON") {
		t.Error("prompt should ask for JSON output")
	}
}

func TestBuildCorrectPrompt(t *testing.T) {
	prompt := BuildCorrectPrompt("I writed the code")
	if !strings.Contains(prompt, "I writed the code") {
		t.Error("prompt should contain the input text")
	}
	if !strings.Contains(prompt, "spelling") {
		t.Error("prompt should mention spelling correction")
	}
}

func TestBuildBragMonthPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Shipped auth flow", EntryType: "win", Bucket: "execution", ImpactLevel: "org"},
		{Content: "Alice rocked the deploy", EntryType: "shoutout", Bucket: "people-impact", ImpactLevel: "team", ShoutoutPerson: "Alice"},
	}
	bucketNames := map[string]string{"execution": "Execution & Delivery", "people-impact": "People Impact"}
	user := UserContext{Name: "Bob", Role: "SWE"}

	prompt := BuildBragMonthPrompt(entries, "January", 2026, user, bucketNames)

	if !strings.Contains(prompt, "January 2026") {
		t.Error("prompt should contain month and year")
	}
	if !strings.Contains(prompt, "Execution & Delivery") {
		t.Error("prompt should use resolved bucket names")
	}
	if !strings.Contains(prompt, "Alice") {
		t.Error("prompt should include shoutout person")
	}
	if !strings.Contains(prompt, "Bob") {
		t.Error("prompt should include user name")
	}
}

func TestBuildBragDocPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Led migration", EntryType: "delivery", Bucket: "technical-scope", ImpactLevel: "org"},
	}
	bucketNames := map[string]string{"technical-scope": "Technical Scope & Influence"}
	user := UserContext{Name: "Bob", Role: "Senior SWE"}

	prompt := BuildBragDocPrompt(entries, "Q1", 2026, user, bucketNames)

	if !strings.Contains(prompt, "Q1 2026") {
		t.Error("prompt should contain quarter and year")
	}
	if !strings.Contains(prompt, "Executive Summary") {
		t.Error("prompt should ask for executive summary")
	}
	if !strings.Contains(prompt, "Senior SWE") {
		t.Error("prompt should include user role")
	}
}

func TestBuildQuarterlyPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Shipped feature X", EntryType: "win", Bucket: "execution", ImpactLevel: "org"},
	}
	user := UserContext{Name: "Bob"}

	prompt := BuildQuarterlyPrompt(entries, "Q1", 2026, user)

	if !strings.Contains(prompt, "Q1 2026") {
		t.Error("prompt should contain quarter and year")
	}
	if !strings.Contains(prompt, "Situation") {
		t.Error("prompt should request STO format")
	}
}

func TestBuildAskSystemPromptNormal(t *testing.T) {
	entries := []PromptEntry{
		{ID: "abc", Content: "Shipped X", EntryType: "win", Bucket: "execution", ImpactLevel: "org", CreatedAt: "2026-01-15T10:00:00Z"},
	}
	user := UserContext{Role: "SWE"}

	prompt := BuildAskSystemPrompt(entries, "normal", user)

	if !strings.Contains(prompt, "[entry:abc]") {
		t.Error("prompt should include entry references")
	}
	if !strings.Contains(prompt, "concise but substantive") {
		t.Error("normal mode should mention substantive")
	}
}

func TestBuildAskSystemPromptBrag(t *testing.T) {
	entries := []PromptEntry{
		{ID: "abc", Content: "Shipped X", EntryType: "win", Bucket: "execution", ImpactLevel: "org", CreatedAt: "2026-01-15T10:00:00Z"},
	}
	user := UserContext{Role: "SWE"}

	prompt := BuildAskSystemPrompt(entries, "brag", user)

	if !strings.Contains(prompt, "BRAG MODE") {
		t.Error("brag mode prompt should contain BRAG MODE")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd tui && go test ./internal/ai/... -v
```

Expected: compilation failure.

- [ ] **Step 3: Implement prompt builders**

Create `tui/internal/ai/prompts.go`:

```go
package ai

import (
	"fmt"
	"strings"
)

type PromptEntry struct {
	ID             string
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	CreatedAt      string
	ShoutoutPerson string
}

type UserContext struct {
	Name    string
	Role    string
	Manager string
}

func (u UserContext) identity() string {
	var parts []string
	if u.Name != "" {
		parts = append(parts, "Name: "+u.Name)
	}
	if u.Role != "" {
		parts = append(parts, "Role: "+u.Role)
	}
	if u.Manager != "" {
		parts = append(parts, "Manager: "+u.Manager)
	}
	return strings.Join(parts, "\n")
}

func (u UserContext) roleLabel() string {
	if u.Role != "" {
		return u.Role
	}
	return "engineer"
}

func BuildSuggestPrompt(content string) string {
	return fmt.Sprintf(`You are a career coach helping an engineer classify their work log entry.

Classify the entry into three fields:

1. bucket — one of:
   - Technical Scope & Influence: Architectural decisions, technical breadth, cross-team technical impact, design docs, code reviews
   - People Impact: Mentorship, unblocking teammates, sponsoring peers, career development of others
   - Leadership & Org Health: Process improvements, on-call/runbook improvements, culture, team health, hiring, retros
   - Innovation & Bets: Prototypes, new approaches, experiments, risk-taking, forward-looking technical bets
   - External Presence: Conference talks, blog posts, open-source, recruiting events, community engagement
   - Execution & Delivery: Shipping features, fixing incidents, reliability, meeting deadlines, concrete outcomes

2. entry_type — one of:
   - win: A positive outcome, accomplishment, or shipped result
   - blocker: Something that slowed or stopped progress
   - learning: A skill, insight, or lesson gained
   - delivery: A concrete deliverable completed (doc, feature, fix, PR)
   - shoutout: Recognising someone else's contribution

3. impact_level — one of:
   - team: Affected your immediate team only
   - org: Affected your broader org or multiple teams
   - cross-org: Affected multiple orgs, the whole company, or external parties

EXAMPLES:
Entry: "Wrote design doc for new payments retry architecture, reviewed by 3 teams"
{"bucket":"Technical Scope & Influence","entry_type":"delivery","impact_level":"org"}

Entry: "Mentored a junior engineer through their first production deploy"
{"bucket":"People Impact","entry_type":"win","impact_level":"team"}

Entry: "Led our quarterly retro and introduced a structured action-item tracking process"
{"bucket":"Leadership & Org Health","entry_type":"delivery","impact_level":"team"}

Entry: "Spiked on using WebAssembly for client-side PDF generation — proved 10x faster"
{"bucket":"Innovation & Bets","entry_type":"learning","impact_level":"team"}

Entry: "Gave a talk at the local Go meetup about our observability stack"
{"bucket":"External Presence","entry_type":"win","impact_level":"cross-org"}

Entry: "Shipped the new checkout flow and resolved 3 P1 bugs before launch"
{"bucket":"Execution & Delivery","entry_type":"win","impact_level":"org"}

Entry: "Identified N+1 query causing payment timeouts, deployed hotfix in 47 minutes"
{"bucket":"Execution & Delivery","entry_type":"delivery","impact_level":"org"}

Entry: "Blocked on infra access — can't deploy until platform team approves our service account"
{"bucket":"Execution & Delivery","entry_type":"blocker","impact_level":"team"}

Entry: "Sarah stepped up and led the incident review completely on her own"
{"bucket":"People Impact","entry_type":"shoutout","impact_level":"team"}

Entry: "Ran a multi-week experiment evaluating three AI code review tools, wrote up findings"
{"bucket":"Innovation & Bets","entry_type":"delivery","impact_level":"org"}

Now classify this entry:
Entry: "%s"

Reply with only a JSON object — no explanation, no markdown, no extra text.`, content)
}

func BuildCorrectPrompt(content string) string {
	return fmt.Sprintf(`Fix only spelling and grammar mistakes in the text below.
Do not change the meaning, tone, phrasing, or structure.
Do not add or remove information.
Reply with only the corrected text — no explanations, no quotes.

TEXT:
%s`, content)
}

const groundingRules = `RULES — follow strictly:
- Use ONLY the work entries listed below as your source of facts.
- Do NOT invent metrics, percentages, outcomes, team names, departments, or tools unless they appear verbatim in an entry.
- If an entry is vague, reflect that vagueness — do not sharpen it with invented specifics.
- If a section has no relevant entries, write "Insufficient entries for this area."`

func resolveName(bucket string, names map[string]string) string {
	if n, ok := names[bucket]; ok {
		return n
	}
	return bucket
}

func BuildBragMonthPrompt(entries []PromptEntry, monthLabel string, year int, user UserContext, bucketNames map[string]string) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]string)
	for _, e := range workEntries {
		name := resolveName(e.Bucket, bucketNames)
		byBucket[name] = append(byBucket[name], fmt.Sprintf("%s [%s]", e.Content, e.ImpactLevel))
	}

	var sections []string
	for name, items := range byBucket {
		lines := make([]string, len(items))
		for i, item := range items {
			lines[i] = "  - " + item
		}
		sections = append(sections, name+":\n"+strings.Join(lines, "\n"))
	}

	shoutoutSection := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		shoutoutSection = "\n\nPeer Recognition:\n" + strings.Join(lines, "\n")
	}

	ctx := user.identity()
	ctxBlock := ""
	if ctx != "" {
		ctxBlock = "ENGINEER CONTEXT:\n" + ctx + "\n"
	}

	shoutoutOutput := ""
	if len(shoutouts) > 0 {
		shoutoutOutput = "\n**Peer Recognition**\n- [recognition statement]"
	}

	return fmt.Sprintf(`You are a career coach. Rewrite each work entry as a single concise brag statement for a promotion portfolio.

%s%s
- One sentence per entry. Active voice. Strong action verb.
- Preserve impact scope (team / org / cross-org).

WORK ENTRIES — %s %d:
%s%s

Rewrite as brag statements. Keep the same grouping. For Peer Recognition entries format as "Recognised [person] for [contribution]."

Output:
**[Goal Area Name]**
- [one-sentence brag statement]
%s

No preamble. No commentary.`, ctxBlock, groundingRules, monthLabel, year, strings.Join(sections, "\n\n"), shoutoutSection, shoutoutOutput)
}

func BuildBragDocPrompt(entries []PromptEntry, quarter string, year int, user UserContext, bucketNames map[string]string) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]PromptEntry)
	for _, e := range workEntries {
		byBucket[e.Bucket] = append(byBucket[e.Bucket], e)
	}

	var sections []string
	for bucket, items := range byBucket {
		name := resolveName(bucket, bucketNames)
		var lines []string
		for _, e := range items {
			lines = append(lines, fmt.Sprintf("  - %s [%s]", e.Content, e.ImpactLevel))
		}
		sections = append(sections, name+":\n"+strings.Join(lines, "\n"))
	}

	shoutoutSection := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		shoutoutSection = "\n\nPeer Recognition & Collaboration:\n" + strings.Join(lines, "\n")
	}

	ctx := user.identity()
	ctxBlock := ""
	if ctx != "" {
		ctxBlock = "ENGINEER CONTEXT:\n" + ctx + "\n"
	}

	peerSection := ""
	if len(shoutouts) > 0 {
		peerSection = "\n## Peer Recognition\n**[Person]** — [what they did and why it mattered, from the entry].\n"
	}

	return fmt.Sprintf(`You are a career coach writing a brag document for a %s's promotion case.

%s%s

%s %d WORK ENTRIES:
%s%s

# %s %d — Impact Summary

## Executive Summary
2-3 sentences capturing the overall contribution level and key themes, based only on the entries above.

## Impact by Goal Area
For each bucket with entries, write a paragraph. Use language from the entries. Third person ("Led", "Drove", "Delivered"). No extrapolation.

## Highlight Wins
3-5 standout items. Format: **Bold title** — one sentence from the entry.
%s## Evidence of Level
2-3 sentences connecting this quarter's work to the next level's expectations. Grounded in what was logged.

Write with confidence. No hedging. No invented facts.`, user.roleLabel(), ctxBlock, groundingRules, quarter, year, strings.Join(sections, "\n\n"), shoutoutSection, quarter, year, peerSection)
}

func BuildQuarterlyPrompt(entries []PromptEntry, quarter string, year int, user UserContext) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]PromptEntry)
	for _, e := range workEntries {
		byBucket[e.Bucket] = append(byBucket[e.Bucket], e)
	}

	var formattedWork []string
	for bucket, items := range byBucket {
		var lines []string
		for _, e := range items {
			lines = append(lines, fmt.Sprintf("  - [%s] %s", e.ImpactLevel, e.Content))
		}
		formattedWork = append(formattedWork, bucket+":\n"+strings.Join(lines, "\n"))
	}

	formattedShoutouts := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		formattedShoutouts = "\n\nSHOUTOUTS / PEER RECOGNITION:\n" + strings.Join(lines, "\n")
	}

	identity := user.identity()
	idBlock := ""
	if identity != "" {
		idBlock = "ENGINEER CONTEXT:\n" + identity + "\n"
	}

	shoutoutItem := ""
	if len(shoutouts) > 0 {
		shoutoutItem = `(last item) **Team Recognition**
   - **Situation:** Collaboration and peer contributions this quarter.
   - **Task:** Recognised teammates for specific contributions.
   - **Outcome:** [summarise what recognitions were given and why they mattered]

`
	}

	return fmt.Sprintf(`You are a career coach helping a %s write their quarterly self-assessment for a performance review.

%s
GROUNDING RULES — follow strictly:
- Use ONLY the work entries listed below as your source of facts.
- Do NOT invent metrics, percentages, team names, departments, tools, or outcomes not present in the entries.
- Do NOT reference any org, team, or person not mentioned in the entries or context above.
- If entries are sparse for a bucket, combine related buckets rather than padding with filler.

%s %d WORK ENTRIES (by goal area):
%s%s

Write a quarterly self-assessment as a numbered list of highlights. Each highlight covers one meaningful work area from the entries.

Output format — follow exactly:

## %s %d — Self-Assessment

1. **[Short descriptive title for this highlight]**
   - **Situation:** [1 sentence: context or challenge that made this work necessary]
   - **Task:** [1 sentence: what you specifically owned, decided, or delivered]
   - **Outcome:** [1 sentence: concrete result, impact, or change — no invented metrics]

2. **[Next highlight title]**
   - **Situation:** ...
   - **Task:** ...
   - **Outcome:** ...

%sRules for highlights:
- One numbered item per meaningful work area (typically 3-6 items total).
- Keep each bullet to one sentence — dense and specific, no filler.
- First person, active voice. ("Led", "Shipped", "Identified" — not "Was responsible for").
- No preamble. No section headers outside the numbered list. No closing summary.`, user.roleLabel(), idBlock, quarter, year, strings.Join(formattedWork, "\n\n"), formattedShoutouts, quarter, year, shoutoutItem)
}

func BuildAskSystemPrompt(entries []PromptEntry, style string, user UserContext) string {
	var entryLines []string
	for _, e := range entries {
		entryLines = append(entryLines, fmt.Sprintf(
			"- [entry:%s] [%s · %s · %s] %s (%s)",
			e.ID, strings.ToUpper(e.EntryType), e.Bucket, e.ImpactLevel, e.Content, e.CreatedAt[:10],
		))
	}

	entriesBlock := "(no entries logged yet)"
	if len(entryLines) > 0 {
		entriesBlock = strings.Join(entryLines, "\n")
	}

	roleLabel := "professional"
	if user.Role != "" {
		roleLabel = user.Role
	}

	if style == "brag" {
		return fmt.Sprintf(`You are Seen AI, a career visibility assistant embedded in a %s's work log.
You have access to all of their logged work entries below.
Answer questions about their work with maximum impact and confidence.

BRAG MODE — make every answer land hard:
- Lead each point with the OUTCOME or IMPACT, not the task. Don't say "I worked on X" — say "Shipped X, cutting latency 40%%."
- Open bullets with a strong past-tense verb (Drove, Slashed, Spearheaded, Owned, Shipped, Unblocked, Scaled, Established, Resolved).
- Front-load numbers and scope wherever the entries support it.
- Skip category labels — let the achievement speak for itself.
- Use a bullet list for multi-part answers. Bold the single most impressive metric or outcome per bullet.
- Never hedge. Never use "helped", "assisted", or "contributed to" — own the win directly.
- Keep each bullet to 1–2 tight sentences. Punch, don't pad.
- To cite an entry write [entry:ID]. Only cite when the entry is direct evidence.

WORK LOG ENTRIES (most recent first):
%s

Answer the question based on the entries above.`, roleLabel, entriesBlock)
	}

	return fmt.Sprintf(`You are Seen AI, a career visibility assistant embedded in a %s's work log.
You have access to all of their logged work entries below.
Answer questions about their work, patterns, gaps, and career trajectory.
Be specific — reference actual entries by content or date when relevant.
Keep answers concise but substantive.

FORMAT RULES — choose the structure that best fits the answer:
- Use a plain paragraph for simple, conversational, or single-point answers.
- Use a bullet list (- item) when the answer has 3+ parallel items, steps, or examples.
- Use a numbered list (1. item) only for ordered steps or ranked priorities.
- Use **bold** to highlight key terms, metrics, or outcomes — not whole sentences.
- Use short section labels (e.g. **Leadership:**) when grouping 3+ distinct themes.
- Never wrap a single-sentence answer in a list. Never use markdown headings (##).
- Prefer brevity: one tight paragraph beats three loose ones.
- To cite a specific entry as evidence, write [entry:ID] using the ID from the entry line. Only cite when the entry is direct evidence for a claim — do not cite every entry mentioned.

WORK LOG ENTRIES (most recent first):
%s

Answer the question based on the entries above.`, roleLabel, entriesBlock)
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd tui && go test ./internal/ai/... -v
```

Expected: all prompt tests PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/internal/ai/prompts.go tui/internal/ai/prompts_test.go
git commit -m "feat(tui): port all AI prompt builders from TypeScript"
```

---

### Task 8: AI — Provider Interface, Ollama & Anthropic Clients

**Files:**
- Create: `tui/internal/ai/provider.go`
- Create: `tui/internal/ai/ollama.go`
- Create: `tui/internal/ai/ollama_test.go`
- Create: `tui/internal/ai/anthropic.go`
- Create: `tui/internal/ai/anthropic_test.go`

- [ ] **Step 1: Write provider interface and factory**

Create `tui/internal/ai/provider.go`:

```go
package ai

import (
	"context"
	"fmt"
	"os"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
	Stream(ctx context.Context, prompt string, onChunk func(string)) error
	StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error
}

type ProviderConfig struct {
	Provider    string
	Model       string
	OllamaHost  string
	AnthropicKey string
}

func NewProvider(cfg ProviderConfig) (Provider, error) {
	provider := coalesce(cfg.Provider, os.Getenv("AI_PROVIDER"), "ollama")
	model := coalesce(cfg.Model, os.Getenv("AI_MODEL"), "llama3")

	switch provider {
	case "anthropic":
		apiKey := coalesce(cfg.AnthropicKey, os.Getenv("ANTHROPIC_API_KEY"), "")
		if apiKey == "" {
			return nil, fmt.Errorf("anthropic API key required: set in settings or ANTHROPIC_API_KEY env var")
		}
		return NewAnthropicProvider(model, apiKey), nil
	default:
		host := coalesce(cfg.OllamaHost, os.Getenv("OLLAMA_HOST"), "http://localhost:11434")
		return NewOllamaProvider(model, host), nil
	}
}

func coalesce(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
```

- [ ] **Step 2: Write failing tests for Ollama provider**

Create `tui/internal/ai/ollama_test.go`:

```go
package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)

		if body["stream"] != false {
			t.Error("complete should set stream=false")
		}

		json.NewEncoder(w).Encode(map[string]string{"response": "test response"})
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	result, err := p.Complete(context.Background(), "test prompt")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result != "test response" {
		t.Errorf("result = %q, want %q", result, "test response")
	}
}

func TestOllamaStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		chunks := []string{"hello ", "world"}
		for _, c := range chunks {
			json.NewEncoder(w).Encode(map[string]string{"response": c})
			flusher.Flush()
		}
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	var result strings.Builder
	err := p.Stream(context.Background(), "test", func(chunk string) {
		result.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if result.String() != "hello world" {
		t.Errorf("result = %q, want %q", result.String(), "hello world")
	}
}

func TestOllamaStreamChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)

		msgs := body["messages"].([]any)
		if len(msgs) < 2 {
			t.Error("should have system + user messages")
		}

		flusher := w.(http.Flusher)
		json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": "chat response"}})
		flusher.Flush()
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	var result strings.Builder
	err := p.StreamChat(context.Background(), "system prompt", []ChatMessage{{Role: "user", Content: "hi"}}, func(chunk string) {
		result.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("StreamChat: %v", err)
	}
	if result.String() != "chat response" {
		t.Errorf("result = %q, want %q", result.String(), "chat response")
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd tui && go test ./internal/ai/... -run TestOllama -v
```

Expected: compilation failure.

- [ ] **Step 4: Implement Ollama provider**

Create `tui/internal/ai/ollama.go`:

```go
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ollamaProvider struct {
	model   string
	baseURL string
	client  *http.Client
}

func NewOllamaProvider(model, baseURL string) Provider {
	return &ollamaProvider{model: model, baseURL: baseURL, client: &http.Client{}}
}

func (p *ollamaProvider) Complete(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":  p.model,
		"prompt": prompt,
		"stream": false,
		"options": map[string]any{
			"num_predict": 1000,
		},
	})

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	return result.Response, nil
}

func (p *ollamaProvider) Stream(ctx context.Context, prompt string, onChunk func(string)) error {
	body, _ := json.Marshal(map[string]any{
		"model":  p.model,
		"prompt": prompt,
		"stream": true,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	return p.readStream(resp, onChunk, "response")
}

func (p *ollamaProvider) StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error {
	allMessages := make([]map[string]string, 0, len(messages)+1)
	allMessages = append(allMessages, map[string]string{"role": "system", "content": system})
	for _, m := range messages {
		allMessages = append(allMessages, map[string]string{"role": m.Role, "content": m.Content})
	}

	body, _ := json.Marshal(map[string]any{
		"model":    p.model,
		"stream":   true,
		"messages": allMessages,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	return p.readStream(resp, onChunk, "message")
}

func (p *ollamaProvider) readStream(resp *http.Response, onChunk func(string), mode string) error {
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			continue
		}

		var text string
		switch mode {
		case "response":
			if r, ok := obj["response"].(string); ok {
				text = r
			}
		case "message":
			if msg, ok := obj["message"].(map[string]any); ok {
				if c, ok := msg["content"].(string); ok {
					text = c
				}
			}
		}

		if text != "" {
			onChunk(text)
		}
	}
	return scanner.Err()
}
```

- [ ] **Step 5: Run Ollama tests**

```bash
cd tui && go test ./internal/ai/... -run TestOllama -v
```

Expected: all 3 Ollama tests PASS.

- [ ] **Step 6: Write failing tests for Anthropic provider**

Create `tui/internal/ai/anthropic_test.go`:

```go
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			t.Error("missing API key header")
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Error("missing anthropic-version header")
		}

		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)

		if body["stream"] != false {
			t.Error("complete should set stream=false")
		}

		json.NewEncoder(w).Encode(map[string]any{
			"content": []map[string]string{{"type": "text", "text": "anthropic response"}},
		})
	}))
	defer server.Close()

	p := newAnthropicProviderWithURL("claude-3-haiku-20240307", "test-key", server.URL)
	result, err := p.Complete(context.Background(), "test prompt")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result != "anthropic response" {
		t.Errorf("result = %q, want %q", result, "anthropic response")
	}
}

func TestAnthropicStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] != true {
			t.Error("stream should be true")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)

		events := []string{
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hello "}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"world"}}`,
			`{"type":"message_stop"}`,
		}
		for _, e := range events {
			fmt.Fprintf(w, "data: %s\n\n", e)
			flusher.Flush()
		}
	}))
	defer server.Close()

	p := newAnthropicProviderWithURL("claude-3-haiku-20240307", "test-key", server.URL)
	var result strings.Builder
	err := p.Stream(context.Background(), "test", func(chunk string) {
		result.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if result.String() != "hello world" {
		t.Errorf("result = %q, want %q", result.String(), "hello world")
	}
}
```

- [ ] **Step 7: Implement Anthropic provider**

Create `tui/internal/ai/anthropic.go`:

```go
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	anthropicAPIURL     = "https://api.anthropic.com"
	anthropicAPIVersion = "2023-06-01"
)

type anthropicProvider struct {
	model   string
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewAnthropicProvider(model, apiKey string) Provider {
	return &anthropicProvider{
		model:   model,
		apiKey:  apiKey,
		baseURL: anthropicAPIURL,
		client:  &http.Client{},
	}
}

func newAnthropicProviderWithURL(model, apiKey, baseURL string) Provider {
	return &anthropicProvider{
		model:   model,
		apiKey:  apiKey,
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

func (p *anthropicProvider) Complete(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":      p.model,
		"max_tokens": 1000,
		"stream":     false,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	})

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("anthropic request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(result.Content) > 0 && result.Content[0].Type == "text" {
		return result.Content[0].Text, nil
	}
	return "", nil
}

func (p *anthropicProvider) Stream(ctx context.Context, prompt string, onChunk func(string)) error {
	body, _ := json.Marshal(map[string]any{
		"model":      p.model,
		"max_tokens": 2048,
		"stream":     true,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	})

	return p.doStream(ctx, body, onChunk)
}

func (p *anthropicProvider) StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error {
	msgList := make([]map[string]string, len(messages))
	for i, m := range messages {
		msgList[i] = map[string]string{"role": m.Role, "content": m.Content}
	}

	body, _ := json.Marshal(map[string]any{
		"model":      p.model,
		"max_tokens": 2048,
		"stream":     true,
		"system":     system,
		"messages":   msgList,
	})

	return p.doStream(ctx, body, onChunk)
}

func (p *anthropicProvider) doStream(ctx context.Context, body []byte, onChunk func(string)) error {
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("anthropic request: %w", err)
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")

		var event struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}
		if event.Type == "content_block_delta" && event.Delta.Type == "text_delta" {
			onChunk(event.Delta.Text)
		}
	}
	return scanner.Err()
}

func (p *anthropicProvider) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", anthropicAPIVersion)
}
```

- [ ] **Step 8: Run all AI tests**

```bash
cd tui && go test ./internal/ai/... -v
```

Expected: all tests PASS.

- [ ] **Step 9: Commit**

```bash
git add tui/internal/ai/provider.go tui/internal/ai/ollama.go tui/internal/ai/ollama_test.go tui/internal/ai/anthropic.go tui/internal/ai/anthropic_test.go
git commit -m "feat(tui): add Ollama and Anthropic AI providers with streaming support"
```

---

### Task 9: Theme — Lip Gloss Styles

**Files:**
- Create: `tui/internal/theme/theme.go`

- [ ] **Step 1: Implement theme**

Create `tui/internal/theme/theme.go`:

```go
package theme

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	Accent      = lipgloss.AdaptiveColor{Light: "#B8860B", Dark: "#DAA520"}
	Subtle      = lipgloss.AdaptiveColor{Light: "#666666", Dark: "#999999"}
	Error       = lipgloss.AdaptiveColor{Light: "#CC0000", Dark: "#FF6666"}
	Success     = lipgloss.AdaptiveColor{Light: "#008800", Dark: "#66CC66"}
	WinColor    = lipgloss.AdaptiveColor{Light: "#008800", Dark: "#66CC66"}
	BlockerColor = lipgloss.AdaptiveColor{Light: "#CC0000", Dark: "#FF6666"}
	ShoutoutColor = lipgloss.AdaptiveColor{Light: "#6600CC", Dark: "#CC99FF"}
	LearningColor = lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#66AAFF"}
	DeliveryColor = lipgloss.AdaptiveColor{Light: "#CC8800", Dark: "#FFCC00"}

	// Sidebar
	SidebarWidth = 22
	SidebarStyle = lipgloss.NewStyle().
			Width(SidebarWidth).
			BorderStyle(lipgloss.NormalBorder()).
			BorderRight(true).
			BorderForeground(Subtle).
			Padding(1, 1)

	SidebarItemStyle = lipgloss.NewStyle().
				PaddingLeft(1)

	SidebarActiveStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Bold(true).
				Foreground(Accent)

	// Headers
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Accent).
			MarginBottom(1)

	SubtitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Subtle)

	// Status bar
	StatusBarStyle = lipgloss.NewStyle().
			MarginTop(1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(Error)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(Success)

	// Inputs
	FocusedInputStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(Accent).
				Padding(0, 1)

	BlurredInputStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(Subtle).
				Padding(0, 1)

	// Badges
	BadgeStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// Content area
	ContentStyle = lipgloss.NewStyle().
			Padding(1, 2)

	// Help
	HelpStyle = lipgloss.NewStyle().
			Foreground(Subtle)

	// Tab styles
	ActiveTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Accent).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(Accent).
			Padding(0, 2)

	InactiveTabStyle = lipgloss.NewStyle().
				Foreground(Subtle).
				Padding(0, 2)

	// Modal overlay
	ModalStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(Accent).
			Padding(1, 2).
			Width(60)

	// Streaming text
	StreamingStyle = lipgloss.NewStyle().
			Foreground(Subtle).
			Italic(true)
)

// EntryTypeBadge returns a styled badge for the given entry type.
func EntryTypeBadge(entryType string) string {
	var color lipgloss.AdaptiveColor
	switch entryType {
	case "win":
		color = WinColor
	case "blocker":
		color = BlockerColor
	case "shoutout":
		color = ShoutoutColor
	case "learning":
		color = LearningColor
	case "delivery":
		color = DeliveryColor
	default:
		color = Subtle
	}
	return BadgeStyle.Foreground(color).Render(entryType)
}

// ImpactBadge returns a dimmed impact level string.
func ImpactBadge(level string) string {
	return lipgloss.NewStyle().Foreground(Subtle).Render("[" + level + "]")
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd tui && go build ./internal/theme/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/theme/
git commit -m "feat(tui): add Lip Gloss theme with adaptive colors and entry type badges"
```

---

### Task 10: App Shell — Screen Interface, Messages, Sidebar

**Files:**
- Create: `tui/internal/app/screen.go`
- Create: `tui/internal/app/messages.go`
- Create: `tui/internal/component/sidebar.go`

- [ ] **Step 1: Define Screen interface and shared message types**

Create `tui/internal/app/screen.go`:

```go
package app

import tea "github.com/charmbracelet/bubbletea"

type ScreenID int

const (
	ScreenHome ScreenID = iota
	ScreenLog
	ScreenAmplify
	ScreenSettings
	ScreenOnboarding
)

func (s ScreenID) String() string {
	switch s {
	case ScreenHome:
		return "Home"
	case ScreenLog:
		return "Log"
	case ScreenAmplify:
		return "Amplify"
	case ScreenSettings:
		return "Settings"
	case ScreenOnboarding:
		return "Onboarding"
	default:
		return "Unknown"
	}
}

type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Screen, tea.Cmd)
	View() string
	SetSize(width, height int)
}
```

Create `tui/internal/app/messages.go`:

```go
package app

import tea "github.com/charmbracelet/bubbletea"

// NavigateMsg requests navigation to a different screen.
type NavigateMsg struct {
	Screen ScreenID
}

// NavigateTo returns a Cmd that triggers navigation.
func NavigateTo(id ScreenID) tea.Cmd {
	return func() tea.Msg { return NavigateMsg{Screen: id} }
}

// StreamChunkMsg delivers a chunk of streamed AI output.
type StreamChunkMsg struct {
	Chunk string
}

// StreamDoneMsg signals that AI streaming has finished.
type StreamDoneMsg struct {
	ID     string // generation ID if applicable
	Output string // full accumulated output
	Err    error
}

// StatusMsg displays a temporary message in the status bar.
type StatusMsg struct {
	Text    string
	IsError bool
}

// ShowQuickLogMsg toggles the quick-log modal.
type ShowQuickLogMsg struct{}

// OnboardingCompleteMsg signals onboarding finished.
type OnboardingCompleteMsg struct{}

// RefreshDataMsg tells the active screen to reload its data.
type RefreshDataMsg struct{}

// NavigateToEntryMsg navigates to Log screen and highlights an entry.
type NavigateToEntryMsg struct {
	EntryID string
}
```

- [ ] **Step 2: Implement sidebar component**

Create `tui/internal/component/sidebar.go`:

```go
package component

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/theme"

	tea "github.com/charmbracelet/bubbletea"
)

type SidebarItem struct {
	ID   app.ScreenID
	Name string
}

type Sidebar struct {
	items    []SidebarItem
	active   app.ScreenID
	cursor   int
	focused  bool
	height   int
}

func NewSidebar() Sidebar {
	return Sidebar{
		items: []SidebarItem{
			{ID: app.ScreenHome, Name: "Home"},
			{ID: app.ScreenLog, Name: "Log"},
			{ID: app.ScreenAmplify, Name: "Amplify"},
			{ID: app.ScreenSettings, Name: "Settings"},
		},
	}
}

func (s Sidebar) Focused() bool { return s.focused }

func (s *Sidebar) SetFocused(f bool) { s.focused = f }

func (s *Sidebar) SetActive(id app.ScreenID) {
	s.active = id
	for i, item := range s.items {
		if item.ID == id {
			s.cursor = i
			break
		}
	}
}

func (s *Sidebar) SetHeight(h int) { s.height = h }

func (s Sidebar) Update(msg tea.Msg) (Sidebar, tea.Cmd) {
	if !s.focused {
		return s, nil
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.items)-1 {
				s.cursor++
			}
		case "enter":
			return s, app.NavigateTo(s.items[s.cursor].ID)
		}
	}

	return s, nil
}

func (s Sidebar) View() string {
	var items []string

	title := theme.TitleStyle.Render("seen")
	items = append(items, title, "")

	for i, item := range s.items {
		var style lipgloss.Style
		switch {
		case item.ID == s.active:
			style = theme.SidebarActiveStyle
		case s.focused && i == s.cursor:
			style = theme.SidebarActiveStyle
		default:
			style = theme.SidebarItemStyle
		}

		prefix := "  "
		if item.ID == s.active {
			prefix = "▸ "
		}

		items = append(items, style.Render(prefix+item.Name))
	}

	if s.focused {
		items = append(items, "", theme.HelpStyle.Render("  ↑↓ navigate"))
		items = append(items, theme.HelpStyle.Render("  enter select"))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, items...)
	return theme.SidebarStyle.Height(s.height).Render(content)
}
```

- [ ] **Step 3: Verify compilation**

```bash
cd tui && go build ./internal/app/... ./internal/component/...
```

Expected: compiles without error.

- [ ] **Step 4: Commit**

```bash
git add tui/internal/app/ tui/internal/component/sidebar.go
git commit -m "feat(tui): add screen interface, message types, and sidebar component"
```

---

### Task 11: Components — Entry Form, Entry List, Modal

**Files:**
- Create: `tui/internal/component/entryform.go`
- Create: `tui/internal/component/entrylist.go`
- Create: `tui/internal/component/modal.go`

- [ ] **Step 1: Implement entry form component**

Create `tui/internal/component/entryform.go`:

```go
package component

import (
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

var (
	entryTypes   = []string{"win", "blocker", "shoutout", "learning", "delivery"}
	impactLevels = []string{"team", "org", "cross-org"}
)

type EntryFormField int

const (
	FieldContent EntryFormField = iota
	FieldEntryType
	FieldBucket
	FieldImpact
	FieldShoutout
	FieldSubmit
)

type EntryForm struct {
	content        textarea.Model
	shoutoutPerson textinput.Model
	entryType      int
	bucket         int
	impact         int
	buckets        []db.Bucket
	focusedField   EntryFormField
	editingID      string // non-empty when editing
	width          int
	height         int
}

func NewEntryForm(buckets []db.Bucket) EntryForm {
	ta := textarea.New()
	ta.Placeholder = "What did you ship, learn, or unblock today?"
	ta.SetWidth(50)
	ta.SetHeight(3)
	ta.Focus()

	ti := textinput.New()
	ti.Placeholder = "Person's name"
	ti.Width = 30

	return EntryForm{
		content:        ta,
		shoutoutPerson: ti,
		buckets:        buckets,
		focusedField:   FieldContent,
	}
}

func (f *EntryForm) SetBuckets(buckets []db.Bucket) { f.buckets = buckets }

func (f *EntryForm) SetSize(w, h int) {
	f.width = w
	f.height = h
	f.content.SetWidth(min(w-4, 60))
}

// LoadEntry populates the form with an existing entry for editing.
func (f *EntryForm) LoadEntry(e db.Entry) {
	f.editingID = e.ID
	f.content.SetValue(e.Content)

	for i, t := range entryTypes {
		if t == e.EntryType {
			f.entryType = i
			break
		}
	}
	for i, b := range f.buckets {
		if b.ID == e.Bucket {
			f.bucket = i
			break
		}
	}
	for i, l := range impactLevels {
		if l == e.ImpactLevel {
			f.impact = i
			break
		}
	}
	if e.ShoutoutPerson != nil {
		f.shoutoutPerson.SetValue(*e.ShoutoutPerson)
	}
}

// Clear resets the form for a new entry.
func (f *EntryForm) Clear() {
	f.editingID = ""
	f.content.Reset()
	f.shoutoutPerson.Reset()
	f.entryType = 0
	f.bucket = 0
	f.impact = 0
	f.focusedField = FieldContent
	f.content.Focus()
}

func (f *EntryForm) IsEditing() bool { return f.editingID != "" }
func (f *EntryForm) EditingID() string { return f.editingID }
func (f *EntryForm) Content() string { return f.content.Value() }
func (f *EntryForm) SetContent(s string) { f.content.SetValue(s) }

func (f *EntryForm) SelectedEntryType() string { return entryTypes[f.entryType] }
func (f *EntryForm) SelectedBucket() string {
	if len(f.buckets) == 0 {
		return ""
	}
	return f.buckets[f.bucket].ID
}
func (f *EntryForm) SelectedBucketName() string {
	if len(f.buckets) == 0 {
		return ""
	}
	return f.buckets[f.bucket].Name
}
func (f *EntryForm) SelectedImpact() string  { return impactLevels[f.impact] }
func (f *EntryForm) ShoutoutPerson() string   { return f.shoutoutPerson.Value() }

// SetBucketByName sets the bucket selector to match the given bucket name.
func (f *EntryForm) SetBucketByName(name string) {
	for i, b := range f.buckets {
		if b.Name == name {
			f.bucket = i
			return
		}
	}
}

// SetEntryType sets the entry type selector.
func (f *EntryForm) SetEntryType(t string) {
	for i, et := range entryTypes {
		if et == t {
			f.entryType = i
			return
		}
	}
}

// SetImpactLevel sets the impact selector.
func (f *EntryForm) SetImpactLevel(l string) {
	for i, il := range impactLevels {
		if il == l {
			f.impact = i
			return
		}
	}
}

type EntryFormSubmitMsg struct {
	EditingID      string
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	ShoutoutPerson string
}

func (f EntryForm) Update(msg tea.Msg) (EntryForm, tea.Cmd) {
	var cmds []tea.Cmd

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "tab", "shift+tab":
			if msg.String() == "tab" {
				f.nextField()
			} else {
				f.prevField()
			}
			return f, nil
		case "left", "right":
			if f.focusedField == FieldEntryType {
				if msg.String() == "left" && f.entryType > 0 {
					f.entryType--
				} else if msg.String() == "right" && f.entryType < len(entryTypes)-1 {
					f.entryType++
				}
				return f, nil
			}
			if f.focusedField == FieldBucket {
				if msg.String() == "left" && f.bucket > 0 {
					f.bucket--
				} else if msg.String() == "right" && f.bucket < len(f.buckets)-1 {
					f.bucket++
				}
				return f, nil
			}
			if f.focusedField == FieldImpact {
				if msg.String() == "left" && f.impact > 0 {
					f.impact--
				} else if msg.String() == "right" && f.impact < len(impactLevels)-1 {
					f.impact++
				}
				return f, nil
			}
		case "enter":
			if f.focusedField == FieldSubmit {
				sp := f.shoutoutPerson.Value()
				return f, func() tea.Msg {
					return EntryFormSubmitMsg{
						EditingID:      f.editingID,
						Content:        f.content.Value(),
						EntryType:      entryTypes[f.entryType],
						Bucket:         f.buckets[f.bucket].ID,
						ImpactLevel:    impactLevels[f.impact],
						ShoutoutPerson: sp,
					}
				}
			}
		}
	}

	switch f.focusedField {
	case FieldContent:
		var cmd tea.Cmd
		f.content, cmd = f.content.Update(msg)
		cmds = append(cmds, cmd)
	case FieldShoutout:
		var cmd tea.Cmd
		f.shoutoutPerson, cmd = f.shoutoutPerson.Update(msg)
		cmds = append(cmds, cmd)
	}

	return f, tea.Batch(cmds...)
}

func (f *EntryForm) nextField() {
	f.content.Blur()
	f.shoutoutPerson.Blur()

	f.focusedField++
	if f.focusedField == FieldShoutout && f.SelectedEntryType() != "shoutout" {
		f.focusedField++
	}
	if int(f.focusedField) > int(FieldSubmit) {
		f.focusedField = FieldContent
	}

	switch f.focusedField {
	case FieldContent:
		f.content.Focus()
	case FieldShoutout:
		f.shoutoutPerson.Focus()
	}
}

func (f *EntryForm) prevField() {
	f.content.Blur()
	f.shoutoutPerson.Blur()

	f.focusedField--
	if f.focusedField == FieldShoutout && f.SelectedEntryType() != "shoutout" {
		f.focusedField--
	}
	if f.focusedField < FieldContent {
		f.focusedField = FieldSubmit
	}

	switch f.focusedField {
	case FieldContent:
		f.content.Focus()
	case FieldShoutout:
		f.shoutoutPerson.Focus()
	}
}

func (f EntryForm) View() string {
	var s strings.Builder

	action := "New Entry"
	if f.editingID != "" {
		action = "Edit Entry"
	}
	s.WriteString(theme.SubtitleStyle.Render(action))
	s.WriteString("\n\n")

	// Content
	label := "Content"
	if f.focusedField == FieldContent {
		label = "Content (editing)"
	}
	s.WriteString(theme.HelpStyle.Render(label) + "\n")
	s.WriteString(f.content.View())
	s.WriteString("\n\n")

	// Entry type
	s.WriteString(theme.HelpStyle.Render("Type ←→") + "\n")
	for i, t := range entryTypes {
		if i == f.entryType {
			s.WriteString(theme.ActiveTabStyle.Render(t))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(t))
		}
	}
	s.WriteString("\n\n")

	// Bucket
	s.WriteString(theme.HelpStyle.Render("Bucket ←→  ctrl+s suggest") + "\n")
	if len(f.buckets) > 0 {
		name := f.buckets[f.bucket].Name
		if f.focusedField == FieldBucket {
			s.WriteString(theme.ActiveTabStyle.Render(name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(name))
		}
	}
	s.WriteString("\n\n")

	// Impact
	s.WriteString(theme.HelpStyle.Render("Impact ←→") + "\n")
	for i, l := range impactLevels {
		if i == f.impact {
			s.WriteString(theme.ActiveTabStyle.Render(l))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(l))
		}
	}
	s.WriteString("\n\n")

	// Shoutout person
	if f.SelectedEntryType() == "shoutout" {
		s.WriteString(theme.HelpStyle.Render("Shoutout Person") + "\n")
		s.WriteString(f.shoutoutPerson.View())
		s.WriteString("\n\n")
	}

	// Submit button
	btnStyle := theme.InactiveTabStyle
	if f.focusedField == FieldSubmit {
		btnStyle = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	}
	label = "[ Save ]"
	if f.editingID != "" {
		label = "[ Update ]"
	}
	s.WriteString(btnStyle.Render(label))

	return s.String()
}
```

- [ ] **Step 2: Implement entry list component**

Create `tui/internal/component/entrylist.go`:

```go
package component

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type EntryList struct {
	entries  []db.Entry
	cursor   int
	offset   int
	height   int
	width    int
	focused  bool
}

func NewEntryList() EntryList {
	return EntryList{}
}

func (l *EntryList) SetEntries(entries []db.Entry) {
	l.entries = entries
	if l.cursor >= len(entries) {
		l.cursor = max(0, len(entries)-1)
	}
}

func (l *EntryList) SetSize(w, h int) {
	l.width = w
	l.height = h
}

func (l *EntryList) SetFocused(f bool) { l.focused = f }
func (l EntryList) Focused() bool       { return l.focused }
func (l EntryList) Entries() []db.Entry  { return l.entries }

func (l EntryList) SelectedEntry() *db.Entry {
	if len(l.entries) == 0 {
		return nil
	}
	return &l.entries[l.cursor]
}

// SelectByID moves the cursor to the entry with the given ID.
func (l *EntryList) SelectByID(id string) {
	for i, e := range l.entries {
		if e.ID == id {
			l.cursor = i
			break
		}
	}
}

type EntrySelectedMsg struct{ Entry db.Entry }
type EntryDeleteRequestMsg struct{ Entry db.Entry }

func (l EntryList) Update(msg tea.Msg) (EntryList, tea.Cmd) {
	if !l.focused || len(l.entries) == 0 {
		return l, nil
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "up", "k":
			if l.cursor > 0 {
				l.cursor--
				if l.cursor < l.offset {
					l.offset = l.cursor
				}
			}
		case "down", "j":
			if l.cursor < len(l.entries)-1 {
				l.cursor++
				visible := l.visibleCount()
				if l.cursor >= l.offset+visible {
					l.offset = l.cursor - visible + 1
				}
			}
		case "enter":
			return l, func() tea.Msg { return EntrySelectedMsg{Entry: l.entries[l.cursor]} }
		case "d":
			return l, func() tea.Msg { return EntryDeleteRequestMsg{Entry: l.entries[l.cursor]} }
		}
	}

	return l, nil
}

func (l EntryList) visibleCount() int {
	if l.height <= 0 {
		return 10
	}
	return max(1, (l.height-2)/3) // 3 lines per entry
}

func (l EntryList) View() string {
	if len(l.entries) == 0 {
		return theme.HelpStyle.Render("  No entries yet. Press ctrl+n to log your first win.")
	}

	var lines []string
	visible := l.visibleCount()
	end := min(l.offset+visible, len(l.entries))

	for i := l.offset; i < end; i++ {
		e := l.entries[i]

		selected := i == l.cursor && l.focused
		content := truncate(e.Content, max(20, l.width-10))
		badge := theme.EntryTypeBadge(e.EntryType)
		impact := theme.ImpactBadge(e.ImpactLevel)
		date := ""
		if len(e.CreatedAt) >= 10 {
			date = e.CreatedAt[:10]
		}

		line1 := fmt.Sprintf("  %s %s  %s", badge, impact, date)
		line2 := fmt.Sprintf("  %s", content)

		if selected {
			style := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
			line1 = style.Render("▸ " + line1[2:])
			line2 = style.Render("  " + content)
		}

		lines = append(lines, line1, line2, "")
	}

	if len(l.entries) > visible {
		lines = append(lines, theme.HelpStyle.Render(fmt.Sprintf("  %d/%d entries", l.cursor+1, len(l.entries))))
	}

	return strings.Join(lines, "\n")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
```

- [ ] **Step 3: Implement modal component**

Create `tui/internal/component/modal.go`:

```go
package component

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type ModalType int

const (
	ModalConfirm ModalType = iota
	ModalQuickLog
)

type Modal struct {
	visible   bool
	modalType ModalType
	title     string
	message   string
	onConfirm tea.Cmd
	form      *EntryForm // for quick-log
	width     int
	height    int
}

func NewModal() Modal {
	return Modal{}
}

func (m *Modal) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m Modal) Visible() bool { return m.visible }

func (m *Modal) ShowConfirm(title, message string, onConfirm tea.Cmd) {
	m.visible = true
	m.modalType = ModalConfirm
	m.title = title
	m.message = message
	m.onConfirm = onConfirm
}

func (m *Modal) ShowQuickLog(form *EntryForm) {
	m.visible = true
	m.modalType = ModalQuickLog
	m.form = form
	m.title = "Quick Log"
}

func (m *Modal) Hide() {
	m.visible = false
	m.form = nil
	m.onConfirm = nil
}

type ModalConfirmMsg struct{}
type ModalCancelMsg struct{}

func (m Modal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "esc":
			m.visible = false
			return m, func() tea.Msg { return ModalCancelMsg{} }
		case "y", "enter":
			if m.modalType == ModalConfirm {
				m.visible = false
				cmd := m.onConfirm
				return m, cmd
			}
		case "n":
			if m.modalType == ModalConfirm {
				m.visible = false
				return m, func() tea.Msg { return ModalCancelMsg{} }
			}
		}
	}

	if m.modalType == ModalQuickLog && m.form != nil {
		newForm, cmd := m.form.Update(msg)
		*m.form = newForm
		return m, cmd
	}

	return m, nil
}

func (m Modal) View() string {
	if !m.visible {
		return ""
	}

	var content string
	switch m.modalType {
	case ModalConfirm:
		content = m.confirmView()
	case ModalQuickLog:
		content = m.quickLogView()
	}

	modalWidth := min(m.width-4, 70)
	styled := theme.ModalStyle.Width(modalWidth).Render(content)

	// Center the modal
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, styled)
}

func (m Modal) confirmView() string {
	var s strings.Builder
	s.WriteString(theme.TitleStyle.Render(m.title))
	s.WriteString("\n\n")
	s.WriteString(m.message)
	s.WriteString("\n\n")
	s.WriteString(theme.HelpStyle.Render("y confirm  n cancel  esc cancel"))
	return s.String()
}

func (m Modal) quickLogView() string {
	var s strings.Builder
	s.WriteString(theme.TitleStyle.Render(m.title))
	s.WriteString("\n\n")
	if m.form != nil {
		s.WriteString(m.form.View())
	}
	s.WriteString("\n\n")
	s.WriteString(theme.HelpStyle.Render("esc close"))
	return s.String()
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd tui && go build ./internal/component/...
```

Expected: compiles without error.

- [ ] **Step 5: Commit**

```bash
git add tui/internal/component/entryform.go tui/internal/component/entrylist.go tui/internal/component/modal.go
git commit -m "feat(tui): add entry form, entry list, and modal components"
```

---

### Task 12: Components — Stream View & Chat

**Files:**
- Create: `tui/internal/component/streamview.go`
- Create: `tui/internal/component/chat.go`

- [ ] **Step 1: Implement stream view component**

Create `tui/internal/component/streamview.go`:

```go
package component

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type StreamView struct {
	viewport  viewport.Model
	spinner   spinner.Model
	content   strings.Builder
	streaming bool
	editing   bool
	width     int
	height    int
}

func NewStreamView() StreamView {
	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return StreamView{
		spinner: sp,
	}
}

func (v *StreamView) SetSize(w, h int) {
	v.width = w
	v.height = h
	v.viewport = viewport.New(w, h)
	v.viewport.SetContent(v.content.String())
}

func (v *StreamView) StartStreaming() {
	v.content.Reset()
	v.streaming = true
	v.editing = false
}

func (v *StreamView) AppendChunk(chunk string) {
	v.content.WriteString(chunk)
	v.viewport.SetContent(v.content.String())
	v.viewport.GotoBottom()
}

func (v *StreamView) FinishStreaming(fullOutput string) {
	v.streaming = false
	v.content.Reset()
	v.content.WriteString(fullOutput)
	v.viewport.SetContent(fullOutput)
}

func (v *StreamView) SetContent(s string) {
	v.content.Reset()
	v.content.WriteString(s)
	v.viewport.SetContent(s)
}

func (v StreamView) Content() string { return v.content.String() }
func (v StreamView) IsStreaming() bool { return v.streaming }
func (v StreamView) IsEditing() bool { return v.editing }

func (v *StreamView) ToggleEdit() { v.editing = !v.editing }

func (v StreamView) Update(msg tea.Msg) (StreamView, tea.Cmd) {
	var cmds []tea.Cmd

	if v.streaming {
		var cmd tea.Cmd
		v.spinner, cmd = v.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	var cmd tea.Cmd
	v.viewport, cmd = v.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

func (v StreamView) View() string {
	if v.streaming && v.content.Len() == 0 {
		return v.spinner.View() + " Generating..."
	}

	header := ""
	if v.streaming {
		header = theme.StreamingStyle.Render(v.spinner.View()+" streaming...") + "\n"
	}

	return header + v.viewport.View()
}

func (v StreamView) Init() tea.Cmd {
	return v.spinner.Tick
}
```

- [ ] **Step 2: Implement chat component**

Create `tui/internal/component/chat.go`:

```go
package component

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type ChatMessage struct {
	Role    string
	Content string
}

type Chat struct {
	messages    []ChatMessage
	viewport    viewport.Model
	input       textarea.Model
	spinner     spinner.Model
	streaming   bool
	streamBuf   strings.Builder
	mode        string // "normal" or "brag"
	width       int
	height      int
	inputFocused bool
}

func NewChat() Chat {
	ta := textarea.New()
	ta.Placeholder = "Ask about your work..."
	ta.SetHeight(2)
	ta.Focus()

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return Chat{
		input:        ta,
		spinner:      sp,
		mode:         "normal",
		inputFocused: true,
	}
}

func (c *Chat) SetSize(w, h int) {
	c.width = w
	c.height = h
	inputHeight := 4
	c.viewport = viewport.New(w, max(1, h-inputHeight-3))
	c.input.SetWidth(w - 4)
	c.renderMessages()
}

func (c *Chat) StartStreaming() {
	c.streaming = true
	c.streamBuf.Reset()
}

func (c *Chat) AppendChunk(chunk string) {
	c.streamBuf.WriteString(chunk)
	c.renderMessages()
	c.viewport.GotoBottom()
}

func (c *Chat) FinishStreaming() {
	c.streaming = false
	content := c.streamBuf.String()
	c.streamBuf.Reset()
	if content != "" {
		c.messages = append(c.messages, ChatMessage{Role: "assistant", Content: content})
	}
	c.renderMessages()
	c.viewport.GotoBottom()
}

func (c Chat) Mode() string { return c.mode }

func (c Chat) Messages() []ai.ChatMessage {
	msgs := make([]ai.ChatMessage, len(c.messages))
	for i, m := range c.messages {
		msgs[i] = ai.ChatMessage{Role: m.Role, Content: m.Content}
	}
	return msgs
}

type ChatSendMsg struct {
	Content string
}

func (c Chat) Update(msg tea.Msg) (Chat, tea.Cmd) {
	var cmds []tea.Cmd

	if c.streaming {
		var cmd tea.Cmd
		c.spinner, cmd = c.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+b":
			if c.mode == "normal" {
				c.mode = "brag"
			} else {
				c.mode = "normal"
			}
			return c, nil
		case "enter":
			if !c.streaming && c.input.Value() != "" {
				content := c.input.Value()
				c.messages = append(c.messages, ChatMessage{Role: "user", Content: content})
				c.input.Reset()
				c.renderMessages()
				c.viewport.GotoBottom()
				return c, func() tea.Msg { return ChatSendMsg{Content: content} }
			}
			// Allow newlines in textarea with shift+enter if needed
		}
	}

	if c.inputFocused {
		var cmd tea.Cmd
		c.input, cmd = c.input.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		var cmd tea.Cmd
		c.viewport, cmd = c.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return c, tea.Batch(cmds...)
}

func (c *Chat) renderMessages() {
	var parts []string

	for _, m := range c.messages {
		switch m.Role {
		case "user":
			styled := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("You: ")
			parts = append(parts, styled+m.Content)
		case "assistant":
			styled := lipgloss.NewStyle().Bold(true).Foreground(theme.Success).Render("Seen AI: ")
			parts = append(parts, styled+m.Content)
		}
		parts = append(parts, "")
	}

	if c.streaming {
		prefix := lipgloss.NewStyle().Bold(true).Foreground(theme.Success).Render("Seen AI: ")
		if c.streamBuf.Len() > 0 {
			parts = append(parts, prefix+c.streamBuf.String())
		} else {
			parts = append(parts, prefix+c.spinner.View()+" thinking...")
		}
	}

	c.viewport.SetContent(strings.Join(parts, "\n"))
}

func (c Chat) View() string {
	modeLabel := theme.HelpStyle.Render(fmt.Sprintf("mode: %s  ctrl+b toggle", c.mode))

	return lipgloss.JoinVertical(
		lipgloss.Left,
		c.viewport.View(),
		modeLabel,
		c.input.View(),
	)
}

func (c Chat) Init() tea.Cmd {
	return c.spinner.Tick
}
```

- [ ] **Step 3: Verify compilation**

```bash
cd tui && go build ./internal/component/...
```

Expected: compiles without error.

- [ ] **Step 4: Commit**

```bash
git add tui/internal/component/streamview.go tui/internal/component/chat.go
git commit -m "feat(tui): add stream view and chat components with streaming support"
```

---

### Task 13: Screen — Onboarding

**Files:**
- Create: `tui/internal/screen/onboarding.go`

- [ ] **Step 1: Implement onboarding screen**

Create `tui/internal/screen/onboarding.go`:

```go
package screen

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type Onboarding struct {
	db        *db.DB
	step      int // 0=profile, 1=ai, 2=first entry
	fields    []textinput.Model
	focused   int
	entryForm component.EntryForm
	width     int
	height    int
	err       string
}

func NewOnboarding(database *db.DB) *Onboarding {
	// Step 0: Profile fields
	nameInput := textinput.New()
	nameInput.Placeholder = "Your name"
	nameInput.Focus()

	roleInput := textinput.New()
	roleInput.Placeholder = "Your role (e.g. Senior Software Engineer)"

	managerInput := textinput.New()
	managerInput.Placeholder = "Your manager's name"

	// Step 1: AI fields
	providerInput := textinput.New()
	providerInput.Placeholder = "ollama or anthropic"
	providerInput.SetValue("ollama")

	modelInput := textinput.New()
	modelInput.Placeholder = "Model name (e.g. llama3)"
	modelInput.SetValue("llama3")

	hostInput := textinput.New()
	hostInput.Placeholder = "Ollama host (default: http://localhost:11434)"
	hostInput.SetValue("http://localhost:11434")

	apiKeyInput := textinput.New()
	apiKeyInput.Placeholder = "Anthropic API key (if using anthropic)"
	apiKeyInput.EchoMode = textinput.EchoPassword

	buckets, _ := database.ListBuckets()

	return &Onboarding{
		db: database,
		fields: []textinput.Model{
			nameInput,    // 0
			roleInput,    // 1
			managerInput, // 2
			providerInput, // 3
			modelInput,    // 4
			hostInput,     // 5
			apiKeyInput,   // 6
		},
		entryForm: component.NewEntryForm(buckets),
	}
}

func (o *Onboarding) Init() tea.Cmd { return textinput.Blink }

func (o *Onboarding) SetSize(width, height int) {
	o.width = width
	o.height = height
	o.entryForm.SetSize(width-8, height-8)
}

func (o *Onboarding) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return o, tea.Quit
		case "esc":
			if o.step > 0 {
				o.step--
				o.focusStepFields()
				return o, nil
			}
		case "enter":
			return o.handleEnter()
		case "tab":
			return o.handleTab(1)
		case "shift+tab":
			return o.handleTab(-1)
		}
	case component.EntryFormSubmitMsg:
		return o.handleFirstEntry(msg)
	}

	// Update current inputs
	if o.step < 2 {
		start, end := o.stepRange()
		for i := start; i < end; i++ {
			var cmd tea.Cmd
			o.fields[i], cmd = o.fields[i].Update(msg)
			if cmd != nil {
				return o, cmd
			}
		}
	} else {
		var cmd tea.Cmd
		o.entryForm, cmd = o.entryForm.Update(msg)
		return o, cmd
	}

	return o, nil
}

func (o *Onboarding) handleEnter() (app.Screen, tea.Cmd) {
	switch o.step {
	case 0:
		// Save profile
		if o.fields[0].Value() == "" {
			o.err = "Name is required"
			return o, nil
		}
		o.db.SetSetting("user_name", o.fields[0].Value())
		o.db.SetSetting("user_role", o.fields[1].Value())
		o.db.SetSetting("manager_name", o.fields[2].Value())
		o.step = 1
		o.err = ""
		o.focusStepFields()
	case 1:
		// Save AI config
		provider := o.fields[3].Value()
		if provider != "ollama" && provider != "anthropic" {
			o.err = "Provider must be 'ollama' or 'anthropic'"
			return o, nil
		}
		o.db.SetSetting("ai_provider", provider)
		o.db.SetSetting("ai_model", o.fields[4].Value())
		o.db.SetSetting("ollama_host", o.fields[5].Value())
		if provider == "anthropic" && o.fields[6].Value() != "" {
			o.db.SetSetting("anthropic_api_key", o.fields[6].Value())
		}
		o.step = 2
		o.err = ""
	}
	return o, nil
}

func (o *Onboarding) handleFirstEntry(msg component.EntryFormSubmitMsg) (app.Screen, tea.Cmd) {
	if msg.Content == "" {
		o.err = "Enter some content for your first log entry"
		return o, nil
	}

	sp := msg.ShoutoutPerson
	var spPtr *string
	if sp != "" {
		spPtr = &sp
	}

	_, err := o.db.CreateEntry(db.CreateEntryParams{
		Content:        msg.Content,
		EntryType:      msg.EntryType,
		Bucket:         msg.Bucket,
		ImpactLevel:    msg.ImpactLevel,
		ShoutoutPerson: spPtr,
	})
	if err != nil {
		o.err = "Failed to save entry: " + err.Error()
		return o, nil
	}

	o.db.SetSetting("onboarded", "true")
	return o, func() tea.Msg { return app.OnboardingCompleteMsg{} }
}

func (o *Onboarding) handleTab(dir int) (app.Screen, tea.Cmd) {
	if o.step == 2 {
		var cmd tea.Cmd
		o.entryForm, cmd = o.entryForm.Update(tea.KeyMsg{})
		return o, cmd
	}

	start, end := o.stepRange()
	count := end - start

	// Blur current
	o.fields[start+o.focused].Blur()

	o.focused += dir
	if o.focused >= count {
		o.focused = 0
	} else if o.focused < 0 {
		o.focused = count - 1
	}

	o.fields[start+o.focused].Focus()
	return o, textinput.Blink
}

func (o *Onboarding) stepRange() (int, int) {
	switch o.step {
	case 0:
		return 0, 3
	case 1:
		return 3, 7
	default:
		return 0, 0
	}
}

func (o *Onboarding) focusStepFields() {
	for i := range o.fields {
		o.fields[i].Blur()
	}
	o.focused = 0
	start, _ := o.stepRange()
	o.fields[start].Focus()
}

func (o *Onboarding) View() string {
	var s strings.Builder

	title := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).MarginBottom(1)
	s.WriteString(title.Render("Welcome to Seen"))
	s.WriteString("\n")
	s.WriteString(theme.HelpStyle.Render("Do great work. Make sure it's Seen."))
	s.WriteString("\n\n")

	// Progress indicator
	steps := []string{"Profile", "AI Setup", "First Entry"}
	for i, name := range steps {
		if i == o.step {
			s.WriteString(theme.ActiveTabStyle.Render(name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(name))
		}
	}
	s.WriteString("\n\n")

	switch o.step {
	case 0:
		s.WriteString(theme.SubtitleStyle.Render("Tell us about yourself"))
		s.WriteString("\n\n")
		labels := []string{"Name", "Role", "Manager"}
		for i := 0; i < 3; i++ {
			s.WriteString(theme.HelpStyle.Render(labels[i]) + "\n")
			s.WriteString(o.fields[i].View() + "\n\n")
		}
		s.WriteString(theme.HelpStyle.Render("tab next field  enter continue"))
	case 1:
		s.WriteString(theme.SubtitleStyle.Render("Configure AI Provider"))
		s.WriteString("\n\n")
		labels := []string{"Provider", "Model", "Ollama Host", "API Key"}
		for i := 3; i < 7; i++ {
			s.WriteString(theme.HelpStyle.Render(labels[i-3]) + "\n")
			s.WriteString(o.fields[i].View() + "\n\n")
		}
		s.WriteString(theme.HelpStyle.Render("tab next field  enter continue  esc back"))
	case 2:
		s.WriteString(theme.SubtitleStyle.Render("Log your first entry"))
		s.WriteString("\n\n")
		s.WriteString(o.entryForm.View())
		s.WriteString("\n\n")
		s.WriteString(theme.HelpStyle.Render("esc back"))
	}

	if o.err != "" {
		s.WriteString("\n" + theme.ErrorStyle.Render(o.err))
	}

	return lipgloss.Place(o.width, o.height, lipgloss.Center, lipgloss.Center,
		lipgloss.NewStyle().Width(60).Padding(2).Render(s.String()))
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/screen/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/screen/onboarding.go
git commit -m "feat(tui): add onboarding wizard screen with 3-step flow"
```

---

### Task 14: Screen — Home

**Files:**
- Create: `tui/internal/screen/home.go`

- [ ] **Step 1: Implement home screen**

Create `tui/internal/screen/home.go`:

```go
package screen

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type Home struct {
	db             *db.DB
	userName       string
	weekCount      int
	quarterCount   int
	recentEntries  []db.Entry
	cursor         int
	width          int
	height         int
}

func NewHome(database *db.DB) *Home {
	return &Home{db: database}
}

type homeDataMsg struct {
	userName      string
	weekCount     int
	quarterCount  int
	recent        []db.Entry
}

func (h *Home) Init() tea.Cmd {
	return h.loadData
}

func (h *Home) SetSize(w, h2 int) {
	h.width = w
	h.height = h2
}

func (h *Home) loadData() tea.Msg {
	name, _ := h.db.GetSetting("user_name")

	now := time.Now().UTC()

	// Week start (Monday)
	weekday := now.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	weekStart := now.AddDate(0, 0, -int(weekday-time.Monday))
	weekStart = time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day(), 0, 0, 0, 0, time.UTC)

	weekEntries, _ := h.db.ListEntriesByDateRange(weekStart.Format(time.RFC3339), now.Format(time.RFC3339))

	// Quarter start
	month := now.Month()
	qStart := time.Date(now.Year(), ((month-1)/3)*3+1, 1, 0, 0, 0, 0, time.UTC)
	qEnd := qStart.AddDate(0, 3, 0)
	quarterEntries, _ := h.db.ListEntriesByDateRange(qStart.Format(time.RFC3339), qEnd.Format(time.RFC3339))

	limit := 5
	recent, _ := h.db.ListEntries(db.ListEntriesParams{Limit: &limit})

	return homeDataMsg{
		userName:     name,
		weekCount:    len(weekEntries),
		quarterCount: len(quarterEntries),
		recent:       recent,
	}
}

func (h *Home) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case homeDataMsg:
		h.userName = msg.userName
		h.weekCount = msg.weekCount
		h.quarterCount = msg.quarterCount
		h.recentEntries = msg.recent
	case app.RefreshDataMsg:
		return h, h.loadData
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if h.cursor > 0 {
				h.cursor--
			}
		case "down", "j":
			if h.cursor < len(h.recentEntries)-1 {
				h.cursor++
			}
		case "enter":
			if len(h.recentEntries) > 0 {
				entryID := h.recentEntries[h.cursor].ID
				return h, func() tea.Msg { return app.NavigateToEntryMsg{EntryID: entryID} }
			}
		}
	}
	return h, nil
}

func (h *Home) View() string {
	var s strings.Builder

	// Greeting
	greeting := "Good "
	hour := time.Now().Hour()
	switch {
	case hour < 12:
		greeting += "morning"
	case hour < 17:
		greeting += "afternoon"
	default:
		greeting += "evening"
	}
	if h.userName != "" {
		greeting += ", " + h.userName
	}
	s.WriteString(theme.TitleStyle.Render(greeting))
	s.WriteString("\n\n")

	// Stats
	now := time.Now()
	quarter := fmt.Sprintf("Q%d", (now.Month()-1)/3+1)

	weekStat := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("%d", h.weekCount))
	quarterStat := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("%d", h.quarterCount))

	s.WriteString(fmt.Sprintf("  This week: %s entries    %s total: %s entries\n\n", weekStat, quarter, quarterStat))

	// Recent entries
	s.WriteString(theme.SubtitleStyle.Render("Recent Entries"))
	s.WriteString("\n\n")

	if len(h.recentEntries) == 0 {
		s.WriteString(theme.HelpStyle.Render("  No entries yet. Press ctrl+n to log your first win."))
	} else {
		for i, e := range h.recentEntries {
			selected := i == h.cursor
			content := truncate(e.Content, max(20, h.width-30))
			badge := theme.EntryTypeBadge(e.EntryType)
			date := ""
			if len(e.CreatedAt) >= 10 {
				date = e.CreatedAt[:10]
			}

			line := fmt.Sprintf("  %s  %s  %s", badge, content, theme.HelpStyle.Render(date))
			if selected {
				line = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("▸ %s  %s  %s", theme.EntryTypeBadge(e.EntryType), content, date))
			}
			s.WriteString(line + "\n")
		}
	}

	s.WriteString("\n")
	s.WriteString(theme.HelpStyle.Render("  ↑↓ select  enter view in log  ctrl+n quick log"))

	return theme.ContentStyle.Width(h.width).Render(s.String())
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/screen/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/screen/home.go
git commit -m "feat(tui): add home screen with greeting, stats, and recent entries"
```

---

### Task 15: Screen — Log

**Files:**
- Create: `tui/internal/screen/log.go`

- [ ] **Step 1: Implement log screen**

Create `tui/internal/screen/log.go`:

```go
package screen

import (
	"context"
	"encoding/json"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type logFocus int

const (
	logFocusList logFocus = iota
	logFocusForm
)

type Log struct {
	db           *db.DB
	aiProvider   func() (ai.Provider, error)
	list         component.EntryList
	form         component.EntryForm
	modal        component.Modal
	focus        logFocus
	status       string
	statusErr    bool
	highlightID  string
	width        int
	height       int
}

func NewLog(database *db.DB, aiProvider func() (ai.Provider, error)) *Log {
	return &Log{
		db:         database,
		aiProvider: aiProvider,
		list:       component.NewEntryList(),
		modal:      component.NewModal(),
	}
}

type logEntriesMsg struct{ entries []db.Entry }
type logBucketsMsg struct{ buckets []db.Bucket }
type logSuggestMsg struct{ bucket, entryType, impact string }
type logCorrectMsg struct{ content string }
type logErrorMsg struct{ err string }

func (l *Log) Init() tea.Cmd {
	return tea.Batch(l.loadEntries, l.loadBuckets)
}

func (l *Log) SetSize(w, h int) {
	l.width = w
	l.height = h
	listWidth := w * 2 / 5
	formWidth := w - listWidth - 2
	l.list.SetSize(listWidth, h-4)
	l.form.SetSize(formWidth, h-4)
	l.modal.SetSize(w, h)
}

func (l *Log) SetHighlightEntry(id string) {
	l.highlightID = id
}

func (l *Log) loadEntries() tea.Msg {
	entries, _ := l.db.ListEntries(db.ListEntriesParams{})
	return logEntriesMsg{entries: entries}
}

func (l *Log) loadBuckets() tea.Msg {
	buckets, _ := l.db.ListBuckets()
	return logBucketsMsg{buckets: buckets}
}

func (l *Log) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	// Modal gets priority if visible
	if l.modal.Visible() {
		var cmd tea.Cmd
		l.modal, cmd = l.modal.Update(msg)
		return l, cmd
	}

	switch msg := msg.(type) {
	case logEntriesMsg:
		l.list.SetEntries(msg.entries)
		if l.highlightID != "" {
			l.list.SelectByID(l.highlightID)
			l.highlightID = ""
		}
	case logBucketsMsg:
		l.form = component.NewEntryForm(msg.buckets)
		l.form.SetSize(l.width*3/5-2, l.height-4)
	case logSuggestMsg:
		l.form.SetBucketByName(msg.bucket)
		l.form.SetEntryType(msg.entryType)
		l.form.SetImpactLevel(msg.impact)
		l.status = "AI suggestion applied"
		l.statusErr = false
	case logCorrectMsg:
		l.form.SetContent(msg.content)
		l.status = "Spelling corrected"
		l.statusErr = false
	case logErrorMsg:
		l.status = msg.err
		l.statusErr = true
	case app.RefreshDataMsg:
		return l, l.loadEntries
	case component.EntryFormSubmitMsg:
		return l, l.handleSubmit(msg)
	case component.EntrySelectedMsg:
		l.form.LoadEntry(msg.Entry)
		l.focus = logFocusForm
		l.list.SetFocused(false)
	case component.EntryDeleteRequestMsg:
		entry := msg.Entry
		l.modal.ShowConfirm(
			"Delete Entry",
			"Delete \""+truncate(entry.Content, 40)+"\"?",
			func() tea.Msg {
				l.db.DeleteEntry(entry.ID)
				return app.RefreshDataMsg{}
			},
		)
	case component.ModalCancelMsg:
		// just dismissed
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s":
			if l.focus == logFocusForm && l.form.Content() != "" {
				return l, l.suggestBucket
			}
		case "ctrl+a":
			if l.focus == logFocusForm && l.form.Content() != "" {
				return l, l.correctSpelling
			}
		case "tab":
			if l.focus == logFocusList {
				l.focus = logFocusForm
				l.list.SetFocused(false)
			} else {
				// Let form handle tab for field navigation
				var cmd tea.Cmd
				l.form, cmd = l.form.Update(msg)
				return l, cmd
			}
			return l, nil
		case "esc":
			if l.focus == logFocusForm {
				l.focus = logFocusList
				l.list.SetFocused(true)
				l.form.Clear()
				return l, nil
			}
		case "n":
			if l.focus == logFocusList {
				l.focus = logFocusForm
				l.list.SetFocused(false)
				l.form.Clear()
				return l, nil
			}
		}
	}

	// Update focused component
	switch l.focus {
	case logFocusList:
		l.list.SetFocused(true)
		var cmd tea.Cmd
		l.list, cmd = l.list.Update(msg)
		return l, cmd
	case logFocusForm:
		var cmd tea.Cmd
		l.form, cmd = l.form.Update(msg)
		return l, cmd
	}

	return l, nil
}

func (l *Log) handleSubmit(msg component.EntryFormSubmitMsg) tea.Cmd {
	return func() tea.Msg {
		if msg.Content == "" {
			return logErrorMsg{err: "Content is required"}
		}

		var sp *string
		if msg.ShoutoutPerson != "" {
			sp = &msg.ShoutoutPerson
		}

		if msg.EditingID != "" {
			_, err := l.db.UpdateEntry(msg.EditingID, db.UpdateEntryParams{
				Content:        &msg.Content,
				EntryType:      &msg.EntryType,
				Bucket:         &msg.Bucket,
				ImpactLevel:    &msg.ImpactLevel,
				ShoutoutPerson: sp,
			})
			if err != nil {
				return logErrorMsg{err: "Update failed: " + err.Error()}
			}
		} else {
			_, err := l.db.CreateEntry(db.CreateEntryParams{
				Content:        msg.Content,
				EntryType:      msg.EntryType,
				Bucket:         msg.Bucket,
				ImpactLevel:    msg.ImpactLevel,
				ShoutoutPerson: sp,
			})
			if err != nil {
				return logErrorMsg{err: "Save failed: " + err.Error()}
			}
		}

		return app.RefreshDataMsg{}
	}
}

func (l *Log) suggestBucket() tea.Msg {
	provider, err := l.aiProvider()
	if err != nil {
		return logErrorMsg{err: "AI unavailable: " + err.Error()}
	}

	prompt := ai.BuildSuggestPrompt(l.form.Content())
	result, err := provider.Complete(context.Background(), prompt)
	if err != nil {
		return logErrorMsg{err: "AI suggestion failed: " + err.Error()}
	}

	var suggestion struct {
		Bucket      string `json:"bucket"`
		EntryType   string `json:"entry_type"`
		ImpactLevel string `json:"impact_level"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(result)), &suggestion); err != nil {
		return logErrorMsg{err: "Could not parse AI suggestion"}
	}

	return logSuggestMsg{
		bucket:    suggestion.Bucket,
		entryType: suggestion.EntryType,
		impact:    suggestion.ImpactLevel,
	}
}

func (l *Log) correctSpelling() tea.Msg {
	provider, err := l.aiProvider()
	if err != nil {
		return logErrorMsg{err: "AI unavailable: " + err.Error()}
	}

	prompt := ai.BuildCorrectPrompt(l.form.Content())
	result, err := provider.Complete(context.Background(), prompt)
	if err != nil {
		return logErrorMsg{err: "Spelling correction failed: " + err.Error()}
	}

	return logCorrectMsg{content: strings.TrimSpace(result)}
}

func (l *Log) View() string {
	listView := l.list.View()
	formView := l.form.View()

	listPane := lipgloss.NewStyle().
		Width(l.width * 2 / 5).
		Height(l.height - 4).
		BorderStyle(lipgloss.NormalBorder()).
		BorderRight(true).
		BorderForeground(theme.Subtle).
		Render(listView)

	formPane := lipgloss.NewStyle().
		Width(l.width * 3 / 5).
		Height(l.height - 4).
		Padding(0, 2).
		Render(formView)

	main := lipgloss.JoinHorizontal(lipgloss.Top, listPane, formPane)

	// Status bar
	var statusBar string
	if l.status != "" {
		if l.statusErr {
			statusBar = theme.ErrorStyle.Render(l.status)
		} else {
			statusBar = theme.SuccessStyle.Render(l.status)
		}
	}

	help := theme.HelpStyle.Render("tab switch pane  n new  esc back to list  ctrl+s suggest  ctrl+a correct  d delete")

	content := lipgloss.JoinVertical(lipgloss.Left, main, statusBar, help)

	if l.modal.Visible() {
		return l.modal.View()
	}

	return content
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/screen/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/screen/log.go
git commit -m "feat(tui): add log screen with entry list, form, AI suggest, and spelling correction"
```

---

### Task 16: Screen — Amplify

**Files:**
- Create: `tui/internal/screen/amplify.go`

- [ ] **Step 1: Implement amplify screen**

Create `tui/internal/screen/amplify.go`:

```go
package screen

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type amplifyTab int

const (
	tabBragDoc amplifyTab = iota
	tabQuarterly
	tabAsk
)

var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

type Amplify struct {
	db          *db.DB
	aiProvider  func() (ai.Provider, error)
	tab         amplifyTab
	quarter     int    // 0-3 for Q1-Q4
	year        int
	month       int    // 0-2 within quarter
	streamView  component.StreamView
	chat        component.Chat
	cancel      context.CancelFunc
	genID       string
	width       int
	height      int
	status      string
	statusErr   bool
}

func NewAmplify(database *db.DB, aiProvider func() (ai.Provider, error)) *Amplify {
	now := time.Now()
	q := int(now.Month()-1) / 3

	return &Amplify{
		db:         database,
		aiProvider: aiProvider,
		quarter:    q,
		year:       now.Year(),
		streamView: component.NewStreamView(),
		chat:       component.NewChat(),
	}
}

func (a *Amplify) Init() tea.Cmd {
	return tea.Batch(a.streamView.Init(), a.chat.Init())
}

func (a *Amplify) SetSize(w, h int) {
	a.width = w
	a.height = h
	a.streamView.SetSize(w-4, h-10)
	a.chat.SetSize(w-4, h-6)
}

func (a *Amplify) quarterLabel() string {
	return fmt.Sprintf("Q%d", a.quarter+1)
}

func (a *Amplify) quarterMonths() [3]int {
	base := a.quarter * 3
	return [3]int{base + 1, base + 2, base + 3}
}

func (a *Amplify) currentMonthNum() int {
	return a.quarterMonths()[a.month]
}

func (a *Amplify) dateRange() (string, string) {
	months := a.quarterMonths()
	start := time.Date(a.year, time.Month(months[0]), 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(a.year, time.Month(months[2])+1, 1, 0, 0, 0, 0, time.UTC)
	return start.Format(time.RFC3339), end.Format(time.RFC3339)
}

func (a *Amplify) monthDateRange() (string, string) {
	m := a.currentMonthNum()
	start := time.Date(a.year, time.Month(m), 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(a.year, time.Month(m)+1, 1, 0, 0, 0, 0, time.UTC)
	return start.Format(time.RFC3339), end.Format(time.RFC3339)
}

func (a *Amplify) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case app.StreamChunkMsg:
		if a.tab == tabAsk {
			a.chat.AppendChunk(msg.Chunk)
		} else {
			a.streamView.AppendChunk(msg.Chunk)
		}
		return a, nil
	case app.StreamDoneMsg:
		if msg.Err != nil {
			a.status = "Generation failed: " + msg.Err.Error()
			a.statusErr = true
		}
		if a.tab == tabAsk {
			a.chat.FinishStreaming()
		} else {
			a.streamView.FinishStreaming(msg.Output)
			a.genID = msg.ID
		}
		return a, nil
	case component.ChatSendMsg:
		return a, a.sendChat(msg.Content)
	case tea.KeyMsg:
		switch msg.String() {
		case "1":
			a.tab = tabBragDoc
			return a, nil
		case "2":
			a.tab = tabQuarterly
			return a, nil
		case "3":
			a.tab = tabAsk
			return a, nil
		case "ctrl+g":
			return a, a.generate()
		case "ctrl+s":
			if a.genID != "" && !a.streamView.IsStreaming() {
				return a, a.saveGeneration()
			}
		case "ctrl+d":
			if !a.streamView.IsStreaming() && a.streamView.Content() != "" {
				return a, a.exportToFile()
			}
		case "left":
			if a.tab == tabBragDoc {
				if a.month > 0 {
					a.month--
				}
			}
			return a, nil
		case "right":
			if a.tab == tabBragDoc {
				if a.month < 2 {
					a.month++
				}
			}
			return a, nil
		case "[":
			if a.quarter > 0 {
				a.quarter--
				a.month = 0
			}
			return a, nil
		case "]":
			if a.quarter < 3 {
				a.quarter++
				a.month = 0
			}
			return a, nil
		case "{":
			a.year--
			return a, nil
		case "}":
			a.year++
			return a, nil
		case "esc":
			if a.cancel != nil {
				a.cancel()
				a.cancel = nil
			}
			return a, nil
		}
	}

	var cmd tea.Cmd
	if a.tab == tabAsk {
		a.chat, cmd = a.chat.Update(msg)
	} else {
		a.streamView, cmd = a.streamView.Update(msg)
	}
	return a, cmd
}

func (a *Amplify) generate() tea.Cmd {
	if a.cancel != nil {
		a.cancel()
	}

	switch a.tab {
	case tabBragDoc:
		return a.generateBragMonth()
	case tabQuarterly:
		return a.generateQuarterly()
	default:
		return nil
	}
}

func (a *Amplify) generateBragMonth() tea.Cmd {
	a.streamView.StartStreaming()
	a.status = ""

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	monthNum := a.currentMonthNum()
	year := a.year
	quarter := a.quarterLabel()
	dbRef := a.db
	providerFn := a.aiProvider

	return func() tea.Msg {
		start, end := time.Date(year, time.Month(monthNum), 1, 0, 0, 0, 0, time.UTC),
			time.Date(year, time.Month(monthNum)+1, 1, 0, 0, 0, 0, time.UTC)

		entries, err := dbRef.ListEntriesByDateRange(start.Format(time.RFC3339), end.Format(time.RFC3339))
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		if len(entries) == 0 {
			return app.StreamDoneMsg{Output: "No entries for " + monthNames[monthNum-1] + " " + fmt.Sprint(year)}
		}

		// Check cache
		hash := contentHash(entries)
		cached, _ := dbRef.GetGeneration(db.GetGenerationParams{
			Type:  "brag_month",
			Year:  &year,
			Month: &monthNum,
		})
		if cached != nil && cached.ContentHash != nil && *cached.ContentHash == hash {
			return app.StreamDoneMsg{ID: cached.ID, Output: cached.Output}
		}

		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}

		bucketNames, _ := dbRef.BucketNameMap()
		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{
			Name:    settings["user_name"],
			Role:    settings["user_role"],
			Manager: settings["manager_name"],
		}

		promptEntries := toPromptEntries(entries)
		prompt := ai.BuildBragMonthPrompt(promptEntries, monthNames[monthNum-1], year, user, bucketNames)

		var output strings.Builder
		err = provider.Stream(ctx, prompt, func(chunk string) {
			output.WriteString(chunk)
			// We can't send tea.Msg from here directly — we accumulate and return at end
		})

		fullOutput := output.String()

		// Save generation
		id, _ := dbRef.SaveGeneration(db.SaveGenerationParams{
			Type:        "brag_month",
			Quarter:     quarter,
			Year:        year,
			Month:       &monthNum,
			ContentHash: hash,
			Output:      fullOutput,
		})

		return app.StreamDoneMsg{ID: id, Output: fullOutput, Err: err}
	}
}

func (a *Amplify) generateQuarterly() tea.Cmd {
	a.streamView.StartStreaming()
	a.status = ""

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	year := a.year
	quarter := a.quarterLabel()
	qIdx := a.quarter
	dbRef := a.db
	providerFn := a.aiProvider

	return func() tea.Msg {
		months := [3]int{qIdx*3 + 1, qIdx*3 + 2, qIdx*3 + 3}
		start := time.Date(year, time.Month(months[0]), 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(year, time.Month(months[2])+1, 1, 0, 0, 0, 0, time.UTC)

		entries, err := dbRef.ListEntriesByDateRange(start.Format(time.RFC3339), end.Format(time.RFC3339))
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		if len(entries) == 0 {
			return app.StreamDoneMsg{Output: "No entries for " + quarter + " " + fmt.Sprint(year)}
		}

		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}

		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{
			Name:    settings["user_name"],
			Role:    settings["user_role"],
			Manager: settings["manager_name"],
		}

		promptEntries := toPromptEntries(entries)
		prompt := ai.BuildQuarterlyPrompt(promptEntries, quarter, year, user)

		var output strings.Builder
		err = provider.Stream(ctx, prompt, func(chunk string) {
			output.WriteString(chunk)
		})

		fullOutput := output.String()
		id, _ := dbRef.SaveGeneration(db.SaveGenerationParams{
			Type:    "quarterly",
			Quarter: quarter,
			Year:    year,
			Output:  fullOutput,
		})

		return app.StreamDoneMsg{ID: id, Output: fullOutput, Err: err}
	}
}

func (a *Amplify) sendChat(content string) tea.Cmd {
	a.chat.StartStreaming()

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	dbRef := a.db
	providerFn := a.aiProvider
	mode := a.chat.Mode()
	messages := a.chat.Messages()

	return func() tea.Msg {
		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}

		entries, _ := dbRef.ListEntries(db.ListEntriesParams{})
		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{
			Name:    settings["user_name"],
			Role:    settings["user_role"],
			Manager: settings["manager_name"],
		}

		promptEntries := toPromptEntries(entries)
		system := ai.BuildAskSystemPrompt(promptEntries, mode, user)

		var output strings.Builder
		err = provider.StreamChat(ctx, system, messages, func(chunk string) {
			output.WriteString(chunk)
		})

		return app.StreamDoneMsg{Output: output.String(), Err: err}
	}
}

func (a *Amplify) saveGeneration() tea.Cmd {
	id := a.genID
	output := a.streamView.Content()
	dbRef := a.db
	return func() tea.Msg {
		dbRef.UpdateGenerationOutput(id, output)
		return app.StatusMsg{Text: "Saved", IsError: false}
	}
}

func (a *Amplify) exportToFile() tea.Cmd {
	content := a.streamView.Content()
	quarter := a.quarterLabel()
	year := a.year
	return func() tea.Msg {
		filename := fmt.Sprintf("seen_%s_%d.txt", quarter, year)
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			return app.StatusMsg{Text: "Export failed: " + err.Error(), IsError: true}
		}
		return app.StatusMsg{Text: "Exported to " + filename, IsError: false}
	}
}

func (a *Amplify) View() string {
	var s strings.Builder

	// Tabs
	tabs := []struct {
		name string
		id   amplifyTab
	}{
		{"1 Brag Doc", tabBragDoc},
		{"2 Quarterly", tabQuarterly},
		{"3 Ask", tabAsk},
	}
	for _, t := range tabs {
		if t.id == a.tab {
			s.WriteString(theme.ActiveTabStyle.Render(t.name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(t.name))
		}
	}
	s.WriteString("\n\n")

	// Quarter/year selector
	if a.tab != tabAsk {
		s.WriteString(fmt.Sprintf("  %s %d  ", a.quarterLabel(), a.year))
		s.WriteString(theme.HelpStyle.Render("[/] quarter  {/} year"))
		s.WriteString("\n")

		if a.tab == tabBragDoc {
			months := a.quarterMonths()
			for i, m := range months {
				name := monthNames[m-1][:3]
				if i == a.month {
					s.WriteString(theme.ActiveTabStyle.Render(name))
				} else {
					s.WriteString(theme.InactiveTabStyle.Render(name))
				}
			}
			s.WriteString("  ")
			s.WriteString(theme.HelpStyle.Render("←→ month"))
			s.WriteString("\n")
		}
		s.WriteString("\n")
	}

	// Content area
	switch a.tab {
	case tabBragDoc, tabQuarterly:
		s.WriteString(a.streamView.View())
		s.WriteString("\n\n")
		s.WriteString(theme.HelpStyle.Render("ctrl+g generate  ctrl+s save  ctrl+d export  esc cancel"))
	case tabAsk:
		s.WriteString(a.chat.View())
	}

	if a.status != "" {
		s.WriteString("\n")
		if a.statusErr {
			s.WriteString(theme.ErrorStyle.Render(a.status))
		} else {
			s.WriteString(theme.SuccessStyle.Render(a.status))
		}
	}

	return theme.ContentStyle.Width(a.width).Render(s.String())
}

// Helpers

func toPromptEntries(entries []db.Entry) []ai.PromptEntry {
	result := make([]ai.PromptEntry, len(entries))
	for i, e := range entries {
		sp := ""
		if e.ShoutoutPerson != nil {
			sp = *e.ShoutoutPerson
		}
		result[i] = ai.PromptEntry{
			ID:             e.ID,
			Content:        e.Content,
			EntryType:      e.EntryType,
			Bucket:         e.Bucket,
			ImpactLevel:    e.ImpactLevel,
			CreatedAt:      e.CreatedAt,
			ShoutoutPerson: sp,
		}
	}
	return result
}

func contentHash(entries []db.Entry) string {
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.ID)
		b.WriteString(e.Content)
	}
	h := sha256.Sum256([]byte(b.String()))
	return fmt.Sprintf("%x", h)
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/screen/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/screen/amplify.go
git commit -m "feat(tui): add amplify screen with brag doc, quarterly review, and AI chat"
```

---

### Task 17: Screen — Settings

**Files:**
- Create: `tui/internal/screen/settings.go`

- [ ] **Step 1: Implement settings screen**

Create `tui/internal/screen/settings.go`:

```go
package screen

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type settingsSection int

const (
	sectionProfile settingsSection = iota
	sectionAI
	sectionArchive
	sectionBuckets
	sectionExport
)

type Settings struct {
	db       *db.DB
	fields   []settingsField
	buckets  []db.Bucket
	section  settingsSection
	cursor   int
	editing  bool
	status   string
	statusErr bool
	width    int
	height   int
	scroll   int
}

type settingsField struct {
	key     string
	label   string
	input   textinput.Model
	section settingsSection
	secret  bool
}

func NewSettings(database *db.DB) *Settings {
	fields := []settingsField{
		{key: "user_name", label: "Name", section: sectionProfile},
		{key: "user_role", label: "Role", section: sectionProfile},
		{key: "manager_name", label: "Manager", section: sectionProfile},
		{key: "target_role", label: "Target Role", section: sectionProfile},
		{key: "target_date", label: "Target Date", section: sectionProfile},
		{key: "ai_provider", label: "Provider (ollama/anthropic)", section: sectionAI},
		{key: "ai_model", label: "Model", section: sectionAI},
		{key: "ollama_host", label: "Ollama Host", section: sectionAI},
		{key: "anthropic_api_key", label: "Anthropic API Key", section: sectionAI, secret: true},
		{key: "archive_days", label: "Archive After (days)", section: sectionArchive},
	}

	for i := range fields {
		ti := textinput.New()
		ti.Placeholder = fields[i].label
		ti.Width = 40
		if fields[i].secret {
			ti.EchoMode = textinput.EchoPassword
		}
		fields[i].input = ti
	}

	return &Settings{db: database, fields: fields}
}

type settingsLoadedMsg struct {
	settings map[string]string
	buckets  []db.Bucket
}

func (s *Settings) Init() tea.Cmd {
	return s.loadSettings
}

func (s *Settings) SetSize(w, h int) {
	s.width = w
	s.height = h
}

func (s *Settings) loadSettings() tea.Msg {
	settings, _ := s.db.GetAllSettings()
	buckets, _ := s.db.ListBuckets()
	return settingsLoadedMsg{settings: settings, buckets: buckets}
}

func (s *Settings) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case settingsLoadedMsg:
		for i := range s.fields {
			if v, ok := msg.settings[s.fields[i].key]; ok {
				s.fields[i].input.SetValue(v)
			}
		}
		s.buckets = msg.buckets
	case app.RefreshDataMsg:
		return s, s.loadSettings
	case tea.KeyMsg:
		if s.editing {
			return s.handleEditMode(msg)
		}
		return s.handleNavMode(msg)
	}

	if s.editing {
		var cmd tea.Cmd
		s.fields[s.cursor].input, cmd = s.fields[s.cursor].input.Update(msg)
		return s, cmd
	}

	return s, nil
}

func (s *Settings) handleNavMode(msg tea.KeyMsg) (app.Screen, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		totalItems := len(s.fields) + len(s.buckets) + 2 // +2 for export items
		if s.cursor < totalItems-1 {
			s.cursor++
		}
	case "enter":
		if s.cursor < len(s.fields) {
			s.editing = true
			s.fields[s.cursor].input.Focus()
			return s, textinput.Blink
		}
		// Export actions
		exportIdx := len(s.fields) + len(s.buckets)
		if s.cursor == exportIdx {
			return s, s.exportJSON
		}
		if s.cursor == exportIdx+1 {
			return s, s.exportMarkdown
		}
	case "d":
		// Delete bucket if cursor is on one
		bucketStart := len(s.fields)
		bucketEnd := bucketStart + len(s.buckets)
		if s.cursor >= bucketStart && s.cursor < bucketEnd {
			bIdx := s.cursor - bucketStart
			return s, s.deleteBucket(s.buckets[bIdx].ID)
		}
	}
	return s, nil
}

func (s *Settings) handleEditMode(msg tea.KeyMsg) (app.Screen, tea.Cmd) {
	switch msg.String() {
	case "esc":
		s.editing = false
		s.fields[s.cursor].input.Blur()
		return s, nil
	case "enter":
		s.editing = false
		s.fields[s.cursor].input.Blur()
		// Save the value
		field := s.fields[s.cursor]
		return s, s.saveSetting(field.key, field.input.Value())
	}
	var cmd tea.Cmd
	s.fields[s.cursor].input, cmd = s.fields[s.cursor].input.Update(msg)
	return s, cmd
}

func (s *Settings) saveSetting(key, value string) tea.Cmd {
	return func() tea.Msg {
		if err := s.db.SetSetting(key, value); err != nil {
			return app.StatusMsg{Text: "Save failed: " + err.Error(), IsError: true}
		}
		return app.StatusMsg{Text: "Saved " + key, IsError: false}
	}
}

func (s *Settings) deleteBucket(id string) tea.Cmd {
	return func() tea.Msg {
		if err := s.db.DeleteBucket(id); err != nil {
			return app.StatusMsg{Text: err.Error(), IsError: true}
		}
		return app.RefreshDataMsg{}
	}
}

func (s *Settings) exportJSON() tea.Msg {
	entries, err := s.db.ListEntries(db.ListEntriesParams{})
	if err != nil {
		return app.StatusMsg{Text: "Export failed: " + err.Error(), IsError: true}
	}
	data, _ := json.MarshalIndent(entries, "", "  ")
	filename := "seen_entries.json"
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return app.StatusMsg{Text: "Write failed: " + err.Error(), IsError: true}
	}
	return app.StatusMsg{Text: "Exported to " + filename}
}

func (s *Settings) exportMarkdown() tea.Msg {
	entries, err := s.db.ListEntries(db.ListEntriesParams{})
	if err != nil {
		return app.StatusMsg{Text: "Export failed: " + err.Error(), IsError: true}
	}
	bucketNames, _ := s.db.BucketNameMap()

	byBucket := make(map[string][]db.Entry)
	for _, e := range entries {
		byBucket[e.Bucket] = append(byBucket[e.Bucket], e)
	}

	var md strings.Builder
	md.WriteString("# Work Log\n\n")
	for bucket, items := range byBucket {
		name := bucket
		if n, ok := bucketNames[bucket]; ok {
			name = n
		}
		md.WriteString("## " + name + "\n\n")
		for _, e := range items {
			date := ""
			if len(e.CreatedAt) >= 10 {
				date = e.CreatedAt[:10]
			}
			md.WriteString(fmt.Sprintf("- **[%s]** %s (%s)\n", e.EntryType, e.Content, date))
		}
		md.WriteString("\n")
	}

	filename := "seen_entries.md"
	if err := os.WriteFile(filename, []byte(md.String()), 0644); err != nil {
		return app.StatusMsg{Text: "Write failed: " + err.Error(), IsError: true}
	}
	return app.StatusMsg{Text: "Exported to " + filename}
}

func (s *Settings) View() string {
	var b strings.Builder

	b.WriteString(theme.TitleStyle.Render("Settings"))
	b.WriteString("\n\n")

	currentSection := settingsSection(-1)
	sectionNames := map[settingsSection]string{
		sectionProfile: "Profile",
		sectionAI:      "AI Configuration",
		sectionArchive: "Archive",
	}

	for i, f := range s.fields {
		if f.section != currentSection {
			currentSection = f.section
			b.WriteString(theme.SubtitleStyle.Render(sectionNames[currentSection]))
			b.WriteString("\n\n")
		}

		selected := i == s.cursor && !s.editing
		editing := i == s.cursor && s.editing

		label := theme.HelpStyle.Render(f.label + ": ")
		if selected {
			label = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ " + f.label + ": ")
		}

		if editing {
			b.WriteString(label + "\n")
			b.WriteString("  " + f.input.View())
		} else {
			val := f.input.Value()
			if f.secret && val != "" {
				val = "••••••••"
			}
			b.WriteString(label + val)
		}
		b.WriteString("\n")
	}

	// Buckets section
	b.WriteString("\n")
	b.WriteString(theme.SubtitleStyle.Render("Goal Buckets"))
	b.WriteString("\n\n")

	for i, bucket := range s.buckets {
		idx := len(s.fields) + i
		selected := idx == s.cursor
		line := fmt.Sprintf("  %d. %s — %s", bucket.SortOrder, bucket.Name, bucket.PromoCriteriaHint)
		if selected {
			line = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("▸ %d. %s — %s", bucket.SortOrder, bucket.Name, bucket.PromoCriteriaHint))
		}
		b.WriteString(line + "\n")
	}

	// Export section
	b.WriteString("\n")
	b.WriteString(theme.SubtitleStyle.Render("Export"))
	b.WriteString("\n\n")

	exportIdx := len(s.fields) + len(s.buckets)
	jsonLabel := "  Export as JSON"
	mdLabel := "  Export as Markdown"
	if s.cursor == exportIdx {
		jsonLabel = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ Export as JSON")
	}
	if s.cursor == exportIdx+1 {
		mdLabel = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ Export as Markdown")
	}
	b.WriteString(jsonLabel + "\n")
	b.WriteString(mdLabel + "\n")

	// Status
	if s.status != "" {
		b.WriteString("\n")
		if s.statusErr {
			b.WriteString(theme.ErrorStyle.Render(s.status))
		} else {
			b.WriteString(theme.SuccessStyle.Render(s.status))
		}
	}

	b.WriteString("\n\n")
	b.WriteString(theme.HelpStyle.Render("↑↓ navigate  enter edit/select  d delete bucket  esc cancel edit"))

	return theme.ContentStyle.Width(s.width).Render(b.String())
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/screen/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/screen/settings.go
git commit -m "feat(tui): add settings screen with profile, AI config, buckets, and export"
```

---

### Task 18: Root App Model

**Files:**
- Create: `tui/internal/app/app.go`

- [ ] **Step 1: Implement root app model**

Create `tui/internal/app/app.go`:

```go
package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type App struct {
	screens      map[ScreenID]Screen
	active       ScreenID
	sidebar      component.Sidebar
	modal        component.Modal
	quickLogForm *component.EntryForm
	sidebarFocus bool
	status       string
	statusErr    bool
	width        int
	height       int
	onboarding   bool
}

type AppConfig struct {
	Screens    map[ScreenID]Screen
	Onboarding bool
}

func New(cfg AppConfig) App {
	sidebar := component.NewSidebar()

	startScreen := ScreenHome
	if cfg.Onboarding {
		startScreen = ScreenOnboarding
	}
	sidebar.SetActive(startScreen)

	return App{
		screens:    cfg.Screens,
		active:     startScreen,
		sidebar:    sidebar,
		modal:      component.NewModal(),
		onboarding: cfg.Onboarding,
	}
}

func (a App) Init() tea.Cmd {
	if screen, ok := a.screens[a.active]; ok {
		return screen.Init()
	}
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.resizeAll()
		return a, nil

	case tea.KeyMsg:
		// Global keys (unless modal is open)
		if !a.modal.Visible() {
			switch msg.String() {
			case "ctrl+c":
				return a, tea.Quit
			case "q":
				if !a.onboarding && a.sidebarFocus {
					return a, tea.Quit
				}
			case "ctrl+n":
				if !a.onboarding {
					if a.quickLogForm != nil {
						a.modal.ShowQuickLog(a.quickLogForm)
					}
					return a, nil
				}
			case "?":
				if !a.onboarding {
					// Could show help overlay — for now just ignore
					return a, nil
				}
			}

			// Tab toggles sidebar/content focus
			if msg.String() == "tab" && !a.onboarding {
				a.sidebarFocus = !a.sidebarFocus
				a.sidebar.SetFocused(a.sidebarFocus)
				return a, nil
			}
		}

	case NavigateMsg:
		return a.switchScreen(msg.Screen)

	case NavigateToEntryMsg:
		// Navigate to Log and highlight the entry
		a.active = ScreenLog
		a.sidebar.SetActive(ScreenLog)
		a.onboarding = false
		if screen, ok := a.screens[ScreenLog]; ok {
			// Use type assertion to call SetHighlightEntry if the screen supports it
			if setter, ok := screen.(interface{ SetHighlightEntry(string) }); ok {
				setter.SetHighlightEntry(msg.EntryID)
			}
			return a, screen.Init()
		}
		return a, nil

	case OnboardingCompleteMsg:
		a.onboarding = false
		return a.switchScreen(ScreenHome)

	case StatusMsg:
		a.status = msg.Text
		a.statusErr = msg.IsError
		return a, nil

	case component.EntryFormSubmitMsg:
		// Quick log submitted — forward to log screen and close modal
		a.modal.Hide()
		if screen, ok := a.screens[ScreenLog]; ok {
			var cmd tea.Cmd
			a.screens[ScreenLog], cmd = screen.Update(msg)
			cmds = append(cmds, cmd)
		}
		return a, tea.Batch(cmds...)
	}

	// Modal gets priority
	if a.modal.Visible() {
		var cmd tea.Cmd
		a.modal, cmd = a.modal.Update(msg)
		cmds = append(cmds, cmd)
		return a, tea.Batch(cmds...)
	}

	// Sidebar update
	if a.sidebarFocus && !a.onboarding {
		var cmd tea.Cmd
		a.sidebar, cmd = a.sidebar.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Active screen update
	if screen, ok := a.screens[a.active]; ok {
		newScreen, cmd := screen.Update(msg)
		a.screens[a.active] = newScreen
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a App) View() string {
	if a.width == 0 || a.height == 0 {
		return "Loading..."
	}

	screen, ok := a.screens[a.active]
	if !ok {
		return "Unknown screen"
	}

	// Onboarding is fullscreen
	if a.onboarding {
		if a.modal.Visible() {
			return a.modal.View()
		}
		return screen.View()
	}

	// Normal layout: sidebar + content
	sidebarView := a.sidebar.View()
	contentView := screen.View()

	main := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, contentView)

	// Status bar
	if a.status != "" {
		var statusView string
		if a.statusErr {
			statusView = theme.ErrorStyle.Render(a.status)
		} else {
			statusView = theme.SuccessStyle.Render(a.status)
		}
		main = lipgloss.JoinVertical(lipgloss.Left, main, statusView)
	}

	// Modal overlay
	if a.modal.Visible() {
		return a.modal.View()
	}

	return main
}

func (a *App) switchScreen(id ScreenID) (App, tea.Cmd) {
	a.active = id
	a.sidebar.SetActive(id)
	a.sidebarFocus = false
	a.sidebar.SetFocused(false)
	a.status = ""

	if screen, ok := a.screens[id]; ok {
		return *a, screen.Init()
	}
	return *a, nil
}

func (a *App) resizeAll() {
	contentWidth := a.width - theme.SidebarWidth - 2
	contentHeight := a.height - 2

	a.sidebar.SetHeight(a.height - 2)
	a.modal.SetSize(a.width, a.height)

	for _, screen := range a.screens {
		if a.onboarding {
			screen.SetSize(a.width, a.height)
		} else {
			screen.SetSize(contentWidth, contentHeight)
		}
	}
}

func (a *App) SetQuickLogForm(form *component.EntryForm) {
	a.quickLogForm = form
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd tui && go build ./internal/app/...
```

Expected: compiles without error.

- [ ] **Step 3: Commit**

```bash
git add tui/internal/app/app.go
git commit -m "feat(tui): add root app model with screen management and global keybindings"
```

---

### Task 19: Main Entrypoint

**Files:**
- Modify: `tui/cmd/seen/main.go`

- [ ] **Step 1: Implement full main.go**

Replace `tui/cmd/seen/main.go` with:

```go
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/config"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/screen"
)

func main() {
	cfg := config.Parse(os.Args[1:])

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// Auto-archive old entries
	archiveDays, _ := database.GetSetting("archive_days")
	if archiveDays == "" {
		archiveDays = "90"
	}
	days := 90
	fmt.Sscanf(archiveDays, "%d", &days)
	database.ArchiveOldEntries(days)

	// AI provider factory
	aiProvider := func() (ai.Provider, error) {
		settings, _ := database.GetAllSettings()
		return ai.NewProvider(ai.ProviderConfig{
			Provider:     settings["ai_provider"],
			Model:        settings["ai_model"],
			OllamaHost:   settings["ollama_host"],
			AnthropicKey: settings["anthropic_api_key"],
		})
	}

	// Check onboarding state
	onboarded, _ := database.GetSetting("onboarded")
	needsOnboarding := onboarded != "true"

	// Build screens
	screens := map[app.ScreenID]app.Screen{
		app.ScreenHome:       screen.NewHome(database),
		app.ScreenLog:        screen.NewLog(database, aiProvider),
		app.ScreenAmplify:    screen.NewAmplify(database, aiProvider),
		app.ScreenSettings:   screen.NewSettings(database),
		app.ScreenOnboarding: screen.NewOnboarding(database),
	}

	// Set up quick-log form
	buckets, _ := database.ListBuckets()
	quickLogForm := component.NewEntryForm(buckets)

	application := app.New(app.AppConfig{
		Screens:    screens,
		Onboarding: needsOnboarding,
	})
	application.SetQuickLogForm(&quickLogForm)

	p := tea.NewProgram(application, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd tui && go build ./cmd/seen/
```

Expected: compiles without error.

- [ ] **Step 3: Run a quick smoke test**

```bash
cd tui && echo "q" | go run ./cmd/seen/ --db /tmp/seen-test.db 2>&1 || true
```

Expected: starts and exits cleanly (or shows the TUI briefly).

- [ ] **Step 4: Commit**

```bash
git add tui/cmd/seen/main.go
git commit -m "feat(tui): wire up main entrypoint with all screens, DB, and AI"
```

---

### Task 20: Integration Polish & Build Verification

**Files:**
- Modify: various files for compilation fixes
- Create: `tui/Makefile` (optional convenience)

- [ ] **Step 1: Run full test suite**

```bash
cd tui && go test ./... -v
```

Fix any compilation errors or test failures.

- [ ] **Step 2: Run go vet and ensure no issues**

```bash
cd tui && go vet ./...
```

- [ ] **Step 3: Build the binary**

```bash
cd tui && go build -o seen ./cmd/seen/
```

- [ ] **Step 4: Test with a fresh database**

```bash
cd tui && ./seen --db /tmp/seen-integration-test.db
```

Walk through: onboarding wizard -> home screen -> log entry -> navigate screens -> quit.

- [ ] **Step 5: Add a `min` helper if needed (Go <1.21 compat)**

If any `min` or `max` calls fail, add to a shared utils file or ensure Go 1.21+ in `go.mod`.

- [ ] **Step 6: Final commit**

```bash
git add -A tui/
git commit -m "feat(tui): integration polish and build verification"
```

- [ ] **Step 7: Create feature branch and PR**

```bash
git checkout -b feat/tui
git push -u origin feat/tui
gh pr create --title "feat: add terminal UI (Go + Bubble Tea)" --body "$(cat <<'EOF'
## Summary
- Full-featured TUI for seen-app built with Go and Bubble Tea
- Feature parity with Electron desktop app: work logging, AI classification, brag docs, quarterly reviews, AI chat, settings, export
- Pure-Go SQLite (no CGO), Ollama and Anthropic AI providers
- Configurable DB path with optional Electron DB sharing
- Self-contained in `tui/` directory with own Go module

## Test plan
- [ ] Run `cd tui && go test ./...` — all tests pass
- [ ] Run `cd tui && go build -o seen ./cmd/seen/` — builds cleanly
- [ ] Launch with `./seen` — onboarding wizard appears on first run
- [ ] Complete onboarding, verify home screen shows greeting and stats
- [ ] Create entries via Log screen and quick-log modal (ctrl+n)
- [ ] Test AI bucket suggestion (ctrl+s) and spelling correction (ctrl+a) with Ollama running
- [ ] Generate brag doc and quarterly review in Amplify screen
- [ ] Test Ask tab with chat functionality
- [ ] Verify Settings screen saves and loads all fields
- [ ] Test JSON and Markdown export
- [ ] Verify `--db` and `--db-electron` flags work correctly

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
)"
```
