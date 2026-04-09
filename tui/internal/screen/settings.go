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
)

type Settings struct {
	db        *db.DB
	fields    []settingsField
	buckets   []db.Bucket
	cursor    int
	editing   bool
	status    string
	statusErr bool
	width, height int
}

type settingsField struct {
	key     string
	label   string
	input   textinput.Model
	section settingsSection
	secret  bool
}

func NewSettings(database *db.DB) *Settings {
	defs := []struct {
		key, label string
		section    settingsSection
		secret     bool
	}{
		{"user_name", "Name", sectionProfile, false},
		{"user_role", "Role", sectionProfile, false},
		{"manager_name", "Manager", sectionProfile, false},
		{"target_role", "Target Role", sectionProfile, false},
		{"target_date", "Target Date", sectionProfile, false},
		{"ai_provider", "Provider (ollama/anthropic)", sectionAI, false},
		{"ai_model", "Model", sectionAI, false},
		{"ollama_host", "Ollama Host", sectionAI, false},
		{"anthropic_api_key", "Anthropic API Key", sectionAI, true},
		{"archive_days", "Archive After (days)", sectionArchive, false},
	}
	fields := make([]settingsField, len(defs))
	for i, d := range defs {
		ti := textinput.New()
		ti.Placeholder = d.label
		ti.Width = 40
		if d.secret {
			ti.EchoMode = textinput.EchoPassword
		}
		fields[i] = settingsField{key: d.key, label: d.label, input: ti, section: d.section, secret: d.secret}
	}
	return &Settings{db: database, fields: fields}
}

type settingsLoadedMsg struct {
	settings map[string]string
	buckets  []db.Bucket
}

func (s *Settings) Init() tea.Cmd { return s.loadSettings }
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
	case app.StatusMsg:
		s.status = msg.Text
		s.statusErr = msg.IsError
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
	total := len(s.fields) + len(s.buckets) + 2
	switch msg.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < total-1 {
			s.cursor++
		}
	case "enter":
		if s.cursor < len(s.fields) {
			s.editing = true
			s.fields[s.cursor].input.Focus()
			return s, textinput.Blink
		}
		exportIdx := len(s.fields) + len(s.buckets)
		if s.cursor == exportIdx {
			return s, s.exportJSON
		}
		if s.cursor == exportIdx+1 {
			return s, s.exportMarkdown
		}
	case "d":
		bStart := len(s.fields)
		bEnd := bStart + len(s.buckets)
		if s.cursor >= bStart && s.cursor < bEnd {
			return s, s.deleteBucket(s.buckets[s.cursor-bStart].ID)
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
		f := s.fields[s.cursor]
		return s, s.saveSetting(f.key, f.input.Value())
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
		return app.StatusMsg{Text: "Saved " + key}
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
	if err := os.WriteFile("seen_entries.json", data, 0644); err != nil {
		return app.StatusMsg{Text: "Write failed: " + err.Error(), IsError: true}
	}
	return app.StatusMsg{Text: "Exported to seen_entries.json"}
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
	if err := os.WriteFile("seen_entries.md", []byte(md.String()), 0644); err != nil {
		return app.StatusMsg{Text: "Write failed: " + err.Error(), IsError: true}
	}
	return app.StatusMsg{Text: "Exported to seen_entries.md"}
}

func (s *Settings) View() string {
	var b strings.Builder
	b.WriteString(theme.TitleStyle.Render("Settings") + "\n\n")

	currentSection := settingsSection(-1)
	sectionNames := map[settingsSection]string{
		sectionProfile: "Profile",
		sectionAI:      "AI Configuration",
		sectionArchive: "Archive",
	}
	for i, f := range s.fields {
		if f.section != currentSection {
			currentSection = f.section
			b.WriteString(theme.SubtitleStyle.Render(sectionNames[currentSection]) + "\n\n")
		}
		selected := i == s.cursor && !s.editing
		editing := i == s.cursor && s.editing
		label := theme.HelpStyle.Render(f.label + ": ")
		if selected {
			label = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ " + f.label + ": ")
		}
		if editing {
			b.WriteString(label + "\n  " + f.input.View())
		} else {
			val := f.input.Value()
			if f.secret && val != "" {
				val = "••••••••"
			}
			b.WriteString(label + val)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n" + theme.SubtitleStyle.Render("Goal Buckets") + "\n\n")
	for i, bucket := range s.buckets {
		idx := len(s.fields) + i
		selected := idx == s.cursor
		line := fmt.Sprintf("  %d. %s — %s", bucket.SortOrder, bucket.Name, bucket.PromoCriteriaHint)
		if selected {
			line = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(
				fmt.Sprintf("▸ %d. %s — %s", bucket.SortOrder, bucket.Name, bucket.PromoCriteriaHint))
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n" + theme.SubtitleStyle.Render("Export") + "\n\n")
	exportIdx := len(s.fields) + len(s.buckets)
	jl := "  Export as JSON"
	ml := "  Export as Markdown"
	if s.cursor == exportIdx {
		jl = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ Export as JSON")
	}
	if s.cursor == exportIdx+1 {
		ml = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("▸ Export as Markdown")
	}
	b.WriteString(jl + "\n" + ml + "\n")

	if s.status != "" {
		b.WriteString("\n")
		if s.statusErr {
			b.WriteString(theme.ErrorStyle.Render(s.status))
		} else {
			b.WriteString(theme.SuccessStyle.Render(s.status))
		}
	}
	b.WriteString("\n\n" + theme.HelpStyle.Render("↑↓ navigate  enter edit/select  d delete bucket  esc cancel edit"))
	return theme.ContentStyle.Width(s.width).Render(b.String())
}
