# Seen TUI — Design Spec

A terminal user interface for seen-app, built with Go and Bubble Tea. Full feature parity with the Electron desktop app, runnable over SSH or any terminal.

## Decisions

- **Language/framework:** Go + Bubble Tea (charmbracelet/bubbletea)
- **Architecture:** Single-model Bubble Tea app with sub-models per screen
- **Location:** `tui/` directory at repo root, self-contained Go module
- **Database:** Pure-Go SQLite via `modernc.org/sqlite`, same schema as Electron app
- **AI providers:** Ollama and Anthropic, raw HTTP (no SDK dependencies)
- **DB path:** Configurable — own default (`~/.seen/seen.db`), optional Electron DB sharing
- **Feature scope:** Full parity with Electron app

## Project Structure

```
tui/
├── go.mod                     # module: github.com/leelakumili/seen-app/tui
├── go.sum
├── cmd/
│   └── seen/
│       └── main.go            # entrypoint, flag parsing, program launch
├── internal/
│   ├── app/
│   │   └── app.go             # root tea.Model, screen stack, navigation
│   ├── screen/
│   │   ├── home.go            # dashboard: greeting, stats, recent entries
│   │   ├── log.go             # entry list + create/edit form
│   │   ├── amplify.go         # brag doc, quarterly review, ask tabs
│   │   ├── settings.go        # profile, AI config, buckets, export
│   │   └── onboarding.go      # first-run wizard
│   ├── component/
│   │   ├── sidebar.go         # navigation sidebar
│   │   ├── entryform.go       # reusable entry create/edit form
│   │   ├── entrylist.go       # filterable entry table
│   │   ├── chat.go            # streaming chat viewport for Ask
│   │   ├── streamview.go      # streaming AI output viewport
│   │   └── modal.go           # confirmation dialogs, quick-log overlay
│   ├── db/
│   │   ├── db.go              # SQLite connection, migrations
│   │   ├── entries.go         # entry CRUD
│   │   ├── buckets.go         # bucket CRUD
│   │   ├── settings.go        # settings get/set/getAll
│   │   └── generations.go     # generation cache get/save
│   ├── ai/
│   │   ├── provider.go        # provider interface + factory
│   │   ├── ollama.go          # Ollama HTTP client
│   │   ├── anthropic.go       # Anthropic API client
│   │   └── prompts.go         # all prompt builders
│   ├── config/
│   │   └── config.go          # DB path resolution, CLI flags, env vars
│   └── theme/
│       └── theme.go           # Lip Gloss styles, colors
```

### Key Dependencies

- `charmbracelet/bubbletea` — TUI framework
- `charmbracelet/bubbles` — textinput, list, table, viewport, spinner
- `charmbracelet/lipgloss` — styling and layout
- `modernc.org/sqlite` — pure-Go SQLite (no CGO)

## Navigation & Screen Flow

### Sidebar

Always visible on the left (~20 chars wide). Shows: Home, Log, Amplify, Settings. Highlighted item = active screen.

- `tab` to toggle focus between sidebar and screen content
- `j/k` or arrow keys to move within sidebar
- `enter` to switch screens

### Onboarding Gate

On startup, check `settings.onboarded`. If not `"true"`, launch the onboarding wizard fullscreen (no sidebar). After completion, transition to normal app.

### Quick Log

`ctrl+n` from any screen opens a modal overlay for fast entry creation. `esc` dismisses it.

### Global Keybindings

| Key | Action |
|-----|--------|
| `ctrl+c` / `q` | Quit |
| `ctrl+n` | Quick log modal |
| `tab` | Toggle sidebar/content focus |
| `?` | Help overlay |

## Screens

### Home

- Greeting: "Good morning/afternoon/evening, {name}"
- Stats: entries this week, entries this quarter
- Recent entries (5 most recent): content truncated, entry type, bucket, timestamp
- Selecting an entry jumps to Log screen with that entry highlighted

### Log

- **Left pane:** entry list, filterable by bucket, sorted newest first
- **Right pane:** entry form (create or edit mode)
- **Form fields:**
  - Content (multi-line textarea)
  - Entry type (selectable: win/blocker/shoutout/learning/delivery)
  - Bucket (selectable from DB, `ctrl+s` for AI suggestion)
  - Impact level (radio: team/org/cross-org)
  - Shoutout person (text input, shown only when type=shoutout)
- **Actions:**
  - `enter` on list entry loads it for editing
  - `d` on list entry prompts delete confirmation
  - `ctrl+a` triggers AI spelling correction on content
- Status bar at bottom for save confirmation / errors

### Amplify

Three tabs switchable with `1`/`2`/`3` or `tab`:

**Tab 1 — Brag Doc:**
- Quarter/year selectors
- Sub-tabs for each month in the quarter
- Viewport showing streamed AI output
- `e` to edit output, `ctrl+s` to save

**Tab 2 — Quarterly Review:**
- Quarter/year selectors
- Viewport showing streamed output (Situation/Task/Outcome format)
- Same edit/save as brag doc
- `ctrl+d` to export to file

**Tab 3 — Ask:**
- Chat viewport (scrollable history)
- Text input at bottom
- `tab` to toggle normal/brag mode
- Streaming responses appear live

### Settings

Vertical form layout with sections:

- **Profile:** name, role, manager, target role, target date
- **AI:** provider toggle (ollama/anthropic), model, host/API key
- **Archive:** days threshold
- **Buckets:** table with name + hint, inline edit, add/delete
- **Export:** "Export JSON" / "Export Markdown" actions

### Onboarding

Three-step fullscreen wizard (no sidebar):

1. Profile info (name, role, manager)
2. AI provider configuration
3. Create first entry

`enter` to advance, `esc`/`backspace` to go back. On completion, sets `onboarded=true`.

## Data Layer

### SQLite

- Open/create DB at configured path on startup
- Enable WAL mode + foreign keys
- Run migrations from embedded SQL (same schema as Electron app)
- Same tables: `entries`, `buckets`, `generations`, `settings`, `feature_flags`, `_migrations`
- Same default buckets seeded on first run

### Database Schema

**entries:** id, content, entry_type (win/blocker/shoutout/learning/delivery), bucket, impact_level (team/org/cross-org), created_at, archived_at, deleted_at, shoutout_person

**buckets:** id, name, promo_criteria_hint, sort_order

**generations:** id, type (brag_doc/quarterly/brag_month), date_range_start, date_range_end, quarter, year, month, content_hash, output, created_at

**settings:** key, value

**feature_flags:** flag, enabled, updated_at

## AI Integration

### Provider Interface

```go
type Provider interface {
    Complete(ctx context.Context, prompt string) (string, error)
    Stream(ctx context.Context, prompt string, onChunk func(string)) error
    StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error
}
```

### Ollama

HTTP calls to `{host}/api/generate` (streaming NDJSON) and `/api/chat`. Default host: `http://localhost:11434`.

### Anthropic

HTTP calls to messages API with `text/event-stream` for streaming. API key from settings or `ANTHROPIC_API_KEY` env var.

### Bubble Tea Integration

- AI calls run as `tea.Cmd` returning `tea.Msg`
- Streaming: goroutine sends chunks through channel, `tea.Cmd` reads and dispatches `StreamChunkMsg`
- Spinner shown while waiting for first chunk
- Cancel with `context.WithCancel` on screen switch or `esc`

### Prompts

Port all prompt builders from `ai/prompts/*.ts`:
- `buildSuggestPrompt` — classify entry into bucket/type/impact
- `buildBragDocPrompt` — monthly brag statements by bucket
- `buildBragMonthPrompt` — monthly brag with month context
- `buildQuarterlyPrompt` — quarterly self-assessment in STO format
- `buildAskSystemPrompt` — chat system prompt (normal/brag modes)
- `buildCorrectPrompt` — spelling/grammar correction

### Caching

SHA256 content hash of entries for a period. If hash matches existing generation, return cached output.

## CLI & Config

### CLI Flags

```
seen                     # launch TUI
seen --db PATH           # use specific DB file
seen --db-electron       # auto-detect Electron app's DB location
```

### DB Path Resolution Order

1. `--db` flag
2. `--db-electron` flag (platform-specific Electron userData path)
3. `SEEN_DB_PATH` env var
4. Default: `~/.seen/seen.db`

### Environment Variables

| Variable | Purpose |
|----------|---------|
| `SEEN_DB_PATH` | Database file path |
| `ANTHROPIC_API_KEY` | Fallback API key |
| `OLLAMA_HOST` | Fallback Ollama host |

No separate config file — settings live in the SQLite `settings` table.

## Theme & Styling

Lip Gloss styles with warm palette echoing the Electron app's `#f5f0e6`:

- **Sidebar:** border highlight on active item, dimmed inactive
- **Headers:** bold, warm amber/gold accent
- **Entry types:** color-coded — win (green), blocker (red), shoutout (purple), learning (blue), delivery (yellow)
- **Impact levels:** dim text suffix `[team]` `[org]` `[cross-org]`
- **Active inputs:** highlighted border on focus
- **AI streaming:** italic/dimmed while streaming, normal on complete
- **Errors:** red status bar
- **Success:** green status bar

Adaptive: `lipgloss.HasDarkBackground()` for light/dark terminals. Graceful fallback to basic ANSI colors.
